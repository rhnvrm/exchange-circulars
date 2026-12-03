"""Content-based state management using markdown frontmatter."""

import hashlib
import os
import re
import tempfile
import threading
from datetime import datetime
from pathlib import Path
from typing import Dict, List, Optional, Tuple

import frontmatter
import yaml


class FrontmatterManager:
    """Manages processing state using markdown frontmatter"""
    
    def __init__(self, content_dir: Path, logger=None):
        self.content_dir = Path(content_dir).resolve()  # Resolve to absolute path immediately
        self.content_dir.mkdir(parents=True, exist_ok=True)
        self.logger = logger or print
        
        # Thread-safe file operations
        self._file_locks = {}
        self._locks_lock = threading.Lock()
        self._index_lock = threading.RLock()
        self._processing_indexes = {}
        self._indexed_file_ids = {}
    
    def _log(self, message: str, level: str = "INFO", item_id: str = None):
        """Helper method for consistent logging"""
        if item_id and callable(self.logger):
            self.logger(message, level, item_id)
        else:
            print(message)
    
    def _get_file_lock(self, file_path: Path) -> threading.Lock:
        """Get or create a lock for a specific file path"""
        str_path = str(file_path.resolve())
        with self._locks_lock:
            if str_path not in self._file_locks:
                self._file_locks[str_path] = threading.Lock()
            return self._file_locks[str_path]
    
    def _atomic_write(self, file_path: Path, content: str) -> bool:
        """Atomically write content to file using temporary file"""
        try:
            # Ensure parent directory exists
            file_path.parent.mkdir(parents=True, exist_ok=True)
            
            # Write to temporary file first
            with tempfile.NamedTemporaryFile(
                mode='w', 
                encoding='utf-8', 
                dir=file_path.parent,
                prefix=f".{file_path.name}.",
                suffix=".tmp",
                delete=False
            ) as tmp_file:
                tmp_file.write(content)
                tmp_path = Path(tmp_file.name)
            
            # Atomic move to final location
            tmp_path.replace(file_path)
            self._refresh_indexed_file(file_path, frontmatter.loads(content))
            return True
            
        except Exception as e:
            self._log(f"Atomic write failed for {file_path}: {e}", "ERROR")
            # Clean up temp file if it exists
            if 'tmp_path' in locals() and tmp_path.exists():
                try:
                    tmp_path.unlink()
                except:
                    pass
            return False
    
    def read_content_file(self, file_path: Path) -> Optional[frontmatter.Post]:
        """Read markdown file with frontmatter"""
        try:
            if not file_path.exists():
                return None
            
            with open(file_path, 'r', encoding='utf-8') as f:
                post = frontmatter.load(f)
            return post
        except Exception as e:
            self._log(f"Error reading content file {file_path}: {e}", "ERROR")
            return None
    
    def write_content_file(self, file_path: Path, content: str, metadata: Dict, processing_state: Dict = None) -> bool:
        """Write markdown file with frontmatter and processing state using atomic operations"""
        file_lock = self._get_file_lock(file_path)
        
        with file_lock:
            try:
                # Always create a fresh post to avoid any state file contamination
                if content.strip().startswith('---'):
                    # Parse existing frontmatter from Claude's output
                    post = frontmatter.loads(content)
                    self._log(f"Parsed existing frontmatter from Claude output", "DEBUG")
                else:
                    # Create new post with content (no frontmatter from Claude)
                    post = frontmatter.Post(content)
                    self._log(f"Created new post from content without frontmatter", "DEBUG")
                
                # Ensure we're not accidentally preserving old state file content
                if post.content.strip() == "Processing in progress...":
                    self._log(f"Warning: Detected state file content, replacing with new content", "WARN")
                    post.content = content
                
                # Add/update pipeline metadata (don't overwrite Claude's metadata)
                pipeline_metadata = {
                    'circular_id': metadata.get('circular_id'),
                    'source': metadata.get('source'),
                    'published_date': metadata.get('published_date'),
                    'pdf_url': metadata.get('pdf_url'),
                    'rss_url': metadata.get('rss_url'),  # Original RSS URL
                    'guid': metadata.get('guid'),
                    'feed_type': metadata.get('feed_type'),
                    **{key: metadata[key] for key in ('circular_no', 'segment', 'exchange_category', 'product') if key in metadata}
                }
                
                # Only add pipeline metadata if not already present from Claude
                for key, value in pipeline_metadata.items():
                    if key not in post.metadata and value is not None:
                        post.metadata[key] = value
                
                if metadata.get('source') == 'indiainx':
                    for key in ('circular_no', 'segment', 'exchange_category', 'product'):
                        if key in metadata:
                            post.metadata[key] = metadata[key]

                # Always add processing state
                if processing_state:
                    post.metadata['processing'] = processing_state
                
                # Set draft status based on processing state
                if processing_state:
                    status = processing_state.get('status', 'draft')
                    if status == 'published':
                        post.metadata['draft'] = False
                    else:
                        post.metadata['draft'] = True
                
                # Use atomic write
                final_content = frontmatter.dumps(post)
                success = self._atomic_write(file_path, final_content)
                
                if success:
                    # Verify file was actually written
                    if file_path.exists() and file_path.stat().st_size > 0:
                        self._log(f"Successfully wrote content file: {file_path} ({file_path.stat().st_size} bytes)", "INFO")
                        return True
                    else:
                        self._log(f"File write claimed success but file missing or empty: {file_path}", "ERROR")
                        return False
                else:
                    self._log(f"Atomic write failed for: {file_path}", "ERROR")
                    return False
                    
            except Exception as e:
                self._log(f"Error writing content file {file_path}: {e}", "ERROR")
                return False
    
    def create_processing_state(self, status: str = "draft", stage: str = "discovered", 
                              processor_version: str = "2.0", content_hash: str = None) -> Dict:
        """Create processing state metadata"""
        return {
            "status": status,
            "stage": stage,
            "processed_at": datetime.now().isoformat(),
            "processor_version": processor_version,
            "content_hash": content_hash or "",
            "attempts": 1
        }
    
    def update_processing_state(self, file_path: Path, updates: Dict) -> bool:
        """Update processing state in existing file"""
        try:
            post = self.read_content_file(file_path)
            if not post:
                return False
            
            # Update processing state
            processing = post.metadata.get('processing', {})
            processing.update(updates)
            processing['last_updated'] = datetime.now().isoformat()
            post.metadata['processing'] = processing
            
            # Write updated file
            with open(file_path, 'w', encoding='utf-8') as f:
                f.write(frontmatter.dumps(post))
            self._refresh_indexed_file(file_path, post)
            
            return True
            
        except Exception as e:
            self._log(f"Error updating processing state for {file_path}: {e}", "ERROR")
            return False
    
    def get_content_hash(self, content: str) -> str:
        """Generate SHA256 hash of content"""
        return hashlib.sha256(content.encode('utf-8')).hexdigest()[:16]
    
    def find_files_by_status(self, status: str) -> List[Path]:
        """Find all content files with specific processing status"""
        matching_files = []
        
        for file_path in self.content_dir.rglob("*.md"):
            post = self.read_content_file(file_path)
            if post and post.metadata.get('processing', {}).get('status') == status:
                matching_files.append(file_path)
        
        return matching_files
    
    def find_files_by_circular_id(self, circular_id: str) -> List[Path]:
        """Find content files by circular_id"""
        matching_files = []
        
        for file_path in self.content_dir.rglob("*.md"):
            post = self.read_content_file(file_path)
            if post and post.metadata.get('circular_id') == circular_id:
                matching_files.append(file_path)
        
        return matching_files
    
    def _refresh_indexed_file(self, file_path: Path, post) -> None:
        """Update loaded indexes after a file is written, including ID changes."""
        file_path = Path(file_path).resolve()
        with self._index_lock:
            for source, index in self._processing_indexes.items():
                file_ids = self._indexed_file_ids[source]
                previous_id = file_ids.pop(file_path, None)
                if previous_id is not None:
                    index[previous_id].discard(file_path)
                circular_id = post.metadata.get('circular_id')
                root = self.content_dir / source if source else self.content_dir
                if circular_id and file_path.is_relative_to(root) and (
                    source is None or post.metadata.get('source') == source
                ):
                    index.setdefault(circular_id, set()).add(file_path)
                    file_ids[file_path] = circular_id

    def _processed_candidates(self, circular_id: str, source: str = None):
        """Scan each source once; keep only paths so status reads stay current."""
        with self._index_lock:
            if source not in self._processing_indexes:
                root = self.content_dir
                if source:
                    root = (root / source).resolve()
                    if not root.is_relative_to(self.content_dir):
                        raise ValueError('Source is outside content directory')
                index = {}
                file_ids = {}
                for file_path in root.rglob('*.md'):
                    post = self.read_content_file(file_path)
                    if post is None or (source and post.metadata.get('source') != source):
                        continue
                    item_id = post.metadata.get('circular_id')
                    if item_id:
                        index.setdefault(item_id, set()).add(file_path)
                        file_ids[file_path] = item_id
                self._processing_indexes[source] = index
                self._indexed_file_ids[source] = file_ids
            return tuple(self._processing_indexes[source].get(circular_id, ()))

    def is_processed(self, circular_id: str, source: str = None) -> bool:
        """Check current state using a source-specific circular ID index."""
        for file_path in self._processed_candidates(circular_id, source):
            post = self.read_content_file(file_path)
            if post and post.metadata.get('circular_id') == circular_id:
                if source and post.metadata.get('source') != source:
                    continue
                
                processing = post.metadata.get('processing', {})
                processing_status = processing.get('status', '')
                processing_stage = processing.get('stage', '')
                
                # Check if file is completed (either status=published/completed OR stage=completed)
                is_status_complete = processing_status in ['published', 'completed']
                is_stage_complete = processing_stage == 'completed'
                has_real_content = post.content.strip() != "Processing in progress..."
                
                # File is processed if it has completed status/stage AND real content
                if (is_status_complete or is_stage_complete) and has_real_content:
                    return True
        
        return False
    
    def write_state_file(self, file_path: Path, metadata: Dict, stage: str, status: str = "processing") -> bool:
        """Write a state-only file during intermediate processing stages"""
        file_lock = self._get_file_lock(file_path)
        
        with file_lock:
            try:
                # Create minimal content for state tracking
                post = frontmatter.Post("Processing in progress...")
                
                # Add metadata
                post.metadata.update(metadata)
                
                # Add processing state
                processing_state = self.create_processing_state(
                    status=status,
                    stage=stage,
                    content_hash=None  # No content hash for state-only files
                )
                post.metadata['processing'] = processing_state
                
                # Set draft status based on processing state
                if status == 'published':
                    post.metadata['draft'] = False
                else:
                    post.metadata['draft'] = True
                
                # Use atomic write
                final_content = frontmatter.dumps(post)
                success = self._atomic_write(file_path, final_content)
                
                if success:
                    self._log(f"Wrote state file at stage '{stage}': {file_path.name}", "DEBUG")
                    return True
                else:
                    self._log(f"Failed to write state file: {file_path}", "ERROR")
                    return False
                    
            except Exception as e:
                self._log(f"Error writing state file {file_path}: {e}", "ERROR")
                return False
    
    def get_processing_stats(self) -> Dict:
        """Get processing statistics from content files"""
        stats = {
            'total': 0,
            'published': 0,
            'draft': 0,
            'failed': 0,
            'processing': 0,
            'by_source': {}
        }
        
        for file_path in self.content_dir.rglob("*.md"):
            post = self.read_content_file(file_path)
            if not post:
                continue
                
            stats['total'] += 1
            
            # Count by status
            status = post.metadata.get('processing', {}).get('status', 'unknown')
            if status in stats:
                stats[status] += 1
            
            # Count by source
            source = post.metadata.get('source', 'unknown')
            if source not in stats['by_source']:
                stats['by_source'][source] = 0
            stats['by_source'][source] += 1
        
        return stats
    
    def clean_filename(self, text: str, max_length: int = 80) -> str:
        """Clean text for use in filename"""
        # Remove HTML tags
        text = re.sub(r'<[^>]+>', '', text)
        # Replace special characters with hyphens
        text = re.sub(r'[^\w\s-]', '', text)
        # Replace whitespace with hyphens
        text = re.sub(r'[-\s]+', '-', text)
        # Remove leading/trailing hyphens
        text = text.strip('-').lower()
        # Truncate to max length
        return text[:max_length]
    
    def generate_content_path(self, source: str, date: str, circular_id: str, title: str = "") -> Path:
        """Generate content file path with input validation"""
        # Input validation
        if not source or not isinstance(source, str):
            raise ValueError("Source must be a non-empty string")
        if not date or not isinstance(date, str):
            raise ValueError("Date must be a non-empty string")
        if not circular_id or not isinstance(circular_id, str):
            raise ValueError("Circular ID must be a non-empty string")
        
        # Validate source against allowed values
        allowed_sources = ["nse", "bse", "sebi", "rbi", "msei", "mcx", "indiainx"]
        if source not in allowed_sources:
            raise ValueError(f"Source must be one of: {allowed_sources}")
        
        # Validate circular_id format (hexadecimal, max 16 chars)
        if not re.match(r'^[a-f0-9]{1,16}$', circular_id):
            raise ValueError("Circular ID must be hexadecimal string, max 16 characters")
        
        # Extract year from date
        try:
            year = datetime.fromisoformat(date.replace('Z', '+00:00')).year
            if year < 2000 or year > 2100:  # Reasonable year range
                raise ValueError(f"Year {year} is outside valid range")
        except Exception as e:
            raise ValueError(f"Invalid date format: {date} - {e}")
        
        # Clean and validate title for filename
        cleaned_title = ""
        if title:
            cleaned_title = self.clean_filename(title)
            if len(cleaned_title) > 100:  # Limit filename length
                cleaned_title = cleaned_title[:100]
        
        # Construct filename with length limits
        if cleaned_title:
            filename = f"{source}-{date[:10]}-{circular_id}-{cleaned_title}.md"
        else:
            filename = f"{source}-{date[:10]}-{circular_id}.md"
        
        # Final filename length check
        if len(filename) > 255:  # Filesystem limit
            self._log(f"Filename too long, truncating: {filename}", "WARNING")
            filename = filename[:251] + ".md"
        
        # Ensure path is within content directory (prevent path traversal)
        content_path = self.content_dir / source / str(year) / filename
        if not str(content_path.resolve()).startswith(str(self.content_dir.resolve())):
            raise ValueError("Generated path is outside content directory")
        
        return content_path
    
    def parse_frontmatter(self, file_path: Path) -> Optional[Dict]:
        """Parse YAML frontmatter from markdown file"""
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                content = f.read()
            
            # Check if file starts with frontmatter
            if not content.startswith('---'):
                return None
            
            # Find end of frontmatter
            end_marker = content.find('\n---', 3)
            if end_marker == -1:
                return None
            
            # Extract and parse YAML
            frontmatter_content = content[3:end_marker].strip()
            return yaml.safe_load(frontmatter_content)
            
        except Exception as e:
            self._log(f"Failed to parse frontmatter from {file_path}: {e}", "ERROR")
            return None
