---
category: trading
circular_id: 07be1c1293df6ab0
date: '2026-12-02'
description: MCX introduces separate Product IDs and Product Names for Call and Put
  option contracts, starting with the segregation of OFCRUDEOILM into OFCRUDEOILMC
  and OFCRUDEOILMP effective December 04, 2026.
draft: false
feed_type: ''
guid: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-688-2026.pdf
impact: medium
impact_ranking: medium
importance_ranking: medium
justification: Segregating option contract symbols into separate Call and Put Product
  IDs impacts member order management, mass order cancellations, and active GTC/GTD
  orders.
pdf_url: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-688-2026.pdf
processing:
  attempts: 1
  content_hash: b5c56a4f1dc16b00
  processed_at: '2026-12-03T07:48:06.682394'
  processor_version: '2.0'
  stage: completed
  status: published
published_date: '2026-12-01T00:00:00+05:30'
rss_url: https://www.mcxindia.com/docs/default-source/circulars/english/2026/december/circular-688-2026.pdf
severity: medium
source: mcx
stocks: []
tags:
- introduction-of-options-contracts
- modification-in-the-contract
- change-in-symbol
- product-launch
- mcx
title: Introduction of Separate Product IDs and Product Name for Call and Put Options
---

## Summary

Multi Commodity Exchange of India Limited (MCX) announced the introduction of separate Product IDs and Product Names for Call and Put option contracts to enhance operational efficiency. Effective December 04, 2026, the existing option symbol `OFCRUDEOILM` will be bifurcated into `OFCRUDEOILMC` (Call Options) and `OFCRUDEOILMP` (Put Options).

## Key Points

- **Product Segregation**: Common Product IDs for option contracts are being replaced with separate Product IDs and Product Names for Call (C) and Put (P) option contracts.
- **Crude Oil Mini Options**: `OFCRUDEOILM` is bifurcated into `OFCRUDEOILMC` (Call) and `OFCRUDEOILMP` (Put) effective December 04, 2026.
- **Mass Order Cancellation**: Members must submit mass order cancellation requests using the respective split Product ID for Call and Put option orders.
- **Active Orders**: All active GTC/GTD orders associated with affected contracts will be cancelled upon introduction of the split Product IDs.
- **No Change to Other Parameters**: Symbol names, API structures, member-facing files (Bhav Copy, Trade Files, RT feeds) remain unchanged. Market Data (MDI, EMDI, EOBI) will reflect the linked product ID.

## Regulatory Changes

- Introduction of bifurcated Product IDs (`OFCRUDEOILMC` and `OFCRUDEOILMP`) for commodity option contracts.
- Requirement for separate order cancellation requests for Call and Put option contracts.

## Compliance Requirements

- Members and vendors must ensure front-end systems and configurations are ready to support split Product IDs for order management and related processes.
- Members must submit separate mass order cancellation requests for Call and Put options when applicable.

## Important Dates

- **Circular Date**: December 02, 2026
- **Effective Date**: December 04, 2026

## Impact Assessment

- Operational impact on member trading terminals, risk management systems, and order management algorithms requiring updates to handle separate Product IDs for Call and Put options.
- Automatic cancellation of active GTC/GTD orders for affected contracts upon product split.