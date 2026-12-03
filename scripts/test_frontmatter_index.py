"""Regression tests for indexed circular processing checks."""

import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import frontmatter

from frontmatter_manager import FrontmatterManager


class ProcessingIndexTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.manager = FrontmatterManager(self.root, logger=lambda *args: None)

    def write(self, source, item_id, status='published', stage='completed',
              content='Circular content', name=None):
        path = self.root / source / '2026' / (name or f'{item_id}.md')
        post = frontmatter.Post(content, circular_id=item_id, source=source,
                                processing={'status': status, 'stage': stage})
        self.assertTrue(self.manager._atomic_write(path, frontmatter.dumps(post)))
        return path

    def test_source_is_scanned_once_and_other_sources_are_not_read(self):
        for item_id in ('one', 'two', 'three'):
            self.write('nse', item_id)
        self.write('bse', 'other')
        with patch.object(self.manager, 'read_content_file',
                          wraps=self.manager.read_content_file) as read:
            self.assertTrue(self.manager.is_processed('one', 'nse'))
            reads_after_build = read.call_count
            self.assertTrue(all(p.args[0].is_relative_to(self.root / 'nse')
                                for p in read.call_args_list))
            self.assertTrue(self.manager.is_processed('two', 'nse'))
            self.assertTrue(self.manager.is_processed('three', 'nse'))
            self.assertFalse(self.manager.is_processed('missing', 'nse'))
            self.assertEqual(read.call_count - reads_after_build, 2)

    def test_new_files_and_state_transitions_update_loaded_indexes(self):
        self.assertFalse(self.manager.is_processed('one', 'nse'))
        self.assertFalse(self.manager.is_processed('one'))
        path = self.write('nse', 'one', status='processing', stage='discovered',
                          content='Processing in progress...')
        self.assertFalse(self.manager.is_processed('one', 'nse'))
        metadata = {'source': 'nse', 'circular_id': 'one'}
        self.assertTrue(self.manager.write_content_file(
            path, 'Published circular', metadata,
            {'status': 'published', 'stage': 'completed'}))
        self.assertTrue(self.manager.is_processed('one', 'nse'))
        self.assertTrue(self.manager.is_processed('one'))
        self.assertTrue(self.manager.write_state_file(path, metadata, 'ai_failed', 'failed'))
        self.assertFalse(self.manager.is_processed('one', 'nse'))

    def test_duplicate_ids_and_completion_rules_are_preserved(self):
        self.write('nse', 'one', content='Processing in progress...', name='placeholder.md')
        self.assertFalse(self.manager.is_processed('one', 'nse'))
        self.write('nse', 'one', status='draft', stage='completed', name='real.md')
        self.assertTrue(self.manager.is_processed('one', 'nse'))
        self.assertFalse(self.manager.is_processed('one', 'bse'))
        self.write('bse', 'one', status='completed', stage='ai_processing')
        self.assertTrue(self.manager.is_processed('one', 'bse'))

    def test_status_updates_id_changes_and_deleted_files(self):
        path = self.write('nse', 'one', status='failed', stage='ai_failed')
        self.assertFalse(self.manager.is_processed('one', 'nse'))
        self.assertTrue(self.manager.update_processing_state(path, {'status': 'completed'}))
        self.assertTrue(self.manager.is_processed('one', 'nse'))
        self.write('nse', 'two', name=path.name)
        self.assertFalse(self.manager.is_processed('one', 'nse'))
        self.assertTrue(self.manager.is_processed('two', 'nse'))
        path.unlink()
        self.assertFalse(self.manager.is_processed('two', 'nse'))

    def test_missing_source_can_receive_new_content(self):
        self.assertFalse(self.manager.is_processed('one', 'mcx'))
        self.write('mcx', 'one')
        self.assertTrue(self.manager.is_processed('one', 'mcx'))


if __name__ == '__main__':
    unittest.main()
