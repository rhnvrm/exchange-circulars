---
category: market-operations
circular_id: 6fe06a9f7c612c88
date: '2026-12-23'
description: NSE circular regarding the CA certificate update and interactive connectivity
  parameters for the Electronic Gold Receipts (EGR) segment.
draft: false
feed_type: ''
guid: https://nsearchives.nseindia.com/content/circulars/EGR78105.pdf
impact: medium
impact_ranking: medium
importance_ranking: medium
justification: Mandatory CA certificate update and interactive connectivity parameter
  changes for EGR segment members.
pdf_url: https://nsearchives.nseindia.com/content/circulars/EGR78105.pdf
processing:
  attempts: 1
  content_hash: defeca0aa25659ce
  processed_at: '2026-12-23T12:09:23.678017'
  processor_version: '2.0'
  stage: completed
  status: published
published_date: '2026-12-23T00:00:00+05:30'
rss_url: https://nsearchives.nseindia.com/content/circulars/EGR78105.pdf
severity: medium
source: nse
stocks: []
tags:
- electronic-gold-receipts
- egr
- connectivity-parameters
- ca-certificate
- mock-trading
title: EGR - Interactive Connectivity Parameters - CA Certificate Update
---

## Summary

National Stock Exchange (NSE) has issued a circular regarding the CA certificate update and interactive connectivity parameters for the Electronic Gold Receipts (EGR) segment, as the existing CA certificate validity expires on February 08, 2027.

## Key Points

- The existing CA certificate validity ends on February 08, 2027.
- An interim coexistence phase allows login via old and/or new CA certificates before the old certificate expires.
- New NEAT Adapter version and new port release date: January 09, 2027.
- Discontinuation of existing port and existing NEAT Adapter version (1.0.25): February 06, 2027.
- New certificate validity: Up to February 06, 2028.

## Regulatory Changes

- Members connecting via Direct connection using NNF API protocols must download and configure the new CA certificate and updated interactive connectivity parameters.

## Compliance Requirements

- Members must download the new CA certificate from the extranet path (/egftp/egcommon/Encryption_CA_Certificate/2027_Certificate) by January 09, 2027.
- Configure new interactive connectivity parameters (Gateway IP: 172.19.14.86, New Port: 11891, Network: 172.19.14.0, Mask: 255.255.255.128, Port: 11860) before the old parameters and certificate are discontinued.

## Important Dates

- January 09, 2027: Release of new port and new NEAT Adapter version; new certificate available on extranet.
- February 06, 2027: Discontinuation of existing port and existing NEAT Adapter version (1.0.25).
- February 08, 2027: Expiry of existing CA certificate.

## Impact Assessment

Trading members active in the EGR segment must update their systems, CA certificates, and connectivity parameters within the specified timelines to avoid disruption in connectivity.