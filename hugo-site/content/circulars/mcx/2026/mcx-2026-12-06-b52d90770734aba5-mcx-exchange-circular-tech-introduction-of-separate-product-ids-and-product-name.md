---
category: trading
circular_id: b52d90770734aba5
date: '2026-12-07'
description: MCX is introducing separate Product IDs and Product Names for Call and
  Put option contracts, starting with SILVER effective December 09, 2026.
draft: false
feed_type: ''
guid: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/mcxtech6972026---introduction-of-separate-product-ids-and-product-name-for-call-and-put-options.pdf
impact: medium
impact_ranking: medium
importance_ranking: medium
justification: Bifurcation of option contracts into separate Call and Put Product
  IDs requires members and vendors to update front-end systems, order management,
  and handle separate order cancellations.
pdf_url: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/mcxtech6972026---introduction-of-separate-product-ids-and-product-name-for-call-and-put-options.pdf
processing:
  attempts: 1
  content_hash: 4501beb0da497673
  processed_at: '2026-12-08T00:35:06.096695'
  processor_version: '2.0'
  stage: completed
  status: published
published_date: '2026-12-06T00:00:00+05:30'
rss_url: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/mcxtech6972026---introduction-of-separate-product-ids-and-product-name-for-call-and-put-options.pdf
severity: medium
source: mcx
stocks:
- SILVER
tags:
- futures-and-options
- change-in-symbol
- product-launch
- market-operations
- mcx
title: Introduction of Separate Product IDs and Product Name for Call and Put Options
---

## Summary

Multi Commodity Exchange of India Limited (MCX) has announced the introduction of separate Product IDs and Product Names for Call (C) and Put (P) option contracts, effective December 09, 2026, starting with the SILVER option contract (bifurcated into OFSILVERC and OFSILVERP).

## Key Points

- Option contracts previously assigned a common Product ID are being segregated into separate Call and Put Product IDs.
- SILVER option contracts (OFSILVER) are bifurcated into OFSILVERC (Call) and OFSILVERP (Put).
- Mass Order Cancellation requests must be submitted using the respective split Product ID for Call and Put options.
- No changes are introduced to Symbol names, Bhav Copy, Trade Files, Real-Time feeds, or existing API structures.
- All active GTC/GTD orders associated with affected contracts will be cancelled upon introduction of split Product IDs.
- Stream Master (excel) on SFTP will be discontinued effective January 1, 2027.

## Regulatory Changes

- Segregation of commodity option symbols into distinct Call and Put product identifiers within the MCXScrips.bcp reference data file.
- Partition ID will represent EOBI and EMDI as stream identifiers.

## Compliance Requirements

- Trading members and vendors must configure front-end systems to support split Product IDs for order management and related processes.
- Members must submit separate cancellation requests for Call and Put option orders where contracts have been split.

## Important Dates

- **December 09, 2026**: Effective date for separate Product IDs and bifurcation of SILVER options.
- **January 01, 2027**: Discontinuation of Stream Master (excel) on SFTP (path: /Common/Contract Master).

## Impact Assessment

Trading members and technology vendors must update their order management systems and front-end applications to handle split product IDs for options, ensure correct mass order cancellations, and adapt to the upcoming discontinuation of the Stream Master file on SFTP.