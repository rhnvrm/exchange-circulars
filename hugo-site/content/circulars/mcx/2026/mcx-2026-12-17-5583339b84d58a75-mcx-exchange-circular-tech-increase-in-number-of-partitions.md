---
category: market-operations
circular_id: 5583339b84d58a75
date: '2026-12-18'
description: MCX is introducing a new Partition 9 effective December 21, 2026, starting
  with the migration of Cardamom agri products and updates to EMDI/EOBI streams.
draft: false
feed_type: ''
guid: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-715-2026223c537d-fc2e-42b6-b89b-4be57ae01802.pdf
impact: medium
impact_ranking: medium
importance_ranking: medium
justification: Introduction of Partition 9 and stream updates for agri products requires
  technical and operational adjustments by members.
pdf_url: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-715-2026223c537d-fc2e-42b6-b89b-4be57ae01802.pdf
processing:
  attempts: 1
  content_hash: d716a316acef512d
  processed_at: '2026-12-18T15:04:50.756832'
  processor_version: '2.0'
  stage: completed
  status: published
published_date: '2026-12-17T00:00:00+05:30'
rss_url: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-715-2026223c537d-fc2e-42b6-b89b-4be57ae01802.pdf
severity: medium
source: mcx
stocks:
- CARDAMOM
tags:
- market-operations
- trading
- mock-trading
- cardamom
title: 'MCX Exchange Circular (TECH) : Increase in Number of Partitions'
---

## Summary

Multi Commodity Exchange of India Limited (MCX) has announced the introduction of a new Partition (Partition 9) effective from December 21, 2026. Agri products, specifically Cardamom, will be initially migrated to this new partition.

## Key Points

- New Partition 9 introduction effective December 21, 2026.
- Cardamom (CARDAMOM) products will initially be migrated to Partition 9.
- Master reference data file (Mcxscrip.bcp) updated on SFTP (/Common/Contract Master).
- Pending GTD and GTC orders for Cardamom products will be cancelled on December 18, 2026, End of Day.
- EMDI will have a new Stream 9 and EOBI will provide tick-by-tick market data for Cardamom products on Stream 9.

## Regulatory Changes

- Integration of a new partition ID (9) representing EOBI and EMDI stream identifiers in accordance with prior technical circulars.

## Compliance Requirements

- Members using ETI API applications must update partition-specific messages.
- Members are advised to make necessary configuration changes and participate in the mock trading session on Saturday, December 19, 2026.

## Important Dates

- December 18, 2026: Cancellation of pending GTD/GTC orders for Cardamom products at End of Day.
- December 19, 2026: Mock trading session.
- December 21, 2026: Go-live date for the new partition.

## Impact Assessment

Members trading agricultural commodities (Cardamom) must update their trading applications, handle order cancellations, and configure new EMDI/EOBI Stream 9 market data feeds to ensure uninterrupted operations.