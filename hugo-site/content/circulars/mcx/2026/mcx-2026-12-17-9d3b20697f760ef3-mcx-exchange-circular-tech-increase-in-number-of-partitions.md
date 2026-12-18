---
category: market-operations
circular_id: 9d3b20697f760ef3
date: '2026-12-18'
description: MCX is introducing a new Partition 9 effective December 21, 2026, migrating
  Cardamom products and updating EMDI and EOBI market data streams.
draft: false
feed_type: ''
guid: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-715-2026.pdf
impact: medium
impact_ranking: medium
importance_ranking: medium
justification: Introduction of Partition 9 and migration of Cardamom products requires
  members to update ETI API applications, master reference data, and participate in
  mock trading.
pdf_url: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-715-2026.pdf
processing:
  attempts: 1
  content_hash: e7d21cb4d7694673
  processed_at: '2026-12-18T14:04:43.546201'
  processor_version: '2.0'
  stage: completed
  status: published
published_date: '2026-12-17T00:00:00+05:30'
rss_url: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-715-2026.pdf
severity: medium
source: mcx
stocks:
- CARDAMOM
tags:
- mock-trading
- market-data
- technology
- commodity
- cardamom
title: 'MCX Exchange Circular (TECH) : Increase in Number of Partitions'
---

## Summary

Multi Commodity Exchange of India Limited (MCX) has announced the introduction of a new Partition (Partition 9) effective from December 21, 2026. Agri products such as CARDAMOM will initially be migrated to this new partition.

## Key Points

- New Partition 9 introduced effective December 21, 2026.
- Cardamom (Agri product) migrated to Partition 9.
- Master reference data file (Mcxscrip.bcp) available on SFTP (/Common/Contract Master).
- Pending GTD and GTC orders for Cardamom products will be cancelled on December 18, 2026, End of Day.
- EMDI will have a new Stream 9 and EOBI will provide tick-by-tick market data on Stream-9.
- Partition ID represents EOBI and EMDI stream identifier.

## Regulatory Changes

- Introduction of Partition 9 and assignment of Stream 9 for EMDI and EOBI market data feeds.

## Compliance Requirements

- Members must update partition-specific messages in ETI API applications.
- Update master reference data from SFTP (Mcxscrip.bcp).
- Test changes in the mock trading session scheduled for Saturday, December 19, 2026.

## Important Dates

- December 18, 2026: Cancellation of pending GTD/GTC orders for Cardamom products at End of Day.
- December 19, 2026: Mock trading session.
- December 21, 2026: Effective date / Go-live for the new partition.

## Impact Assessment

- Operational changes for members trading Cardamom and utilizing EMDI/EOBI market data streams, requiring updates to API applications and network configurations.