---
updatedAt: 2026-11-10T10:22:25.000Z
agentTools:
  projectIndex: https://docs.yellowcard.engineering/llms.txt
---

# Payment Reasons

To abide by the travel rules and financial reporting requirements, we require to know the reason for a sender making withdrawal.

When submitting a send request, the `reason` field should be included with one of the following options.

> gift\
> bills\
> groceries\
> travel\
> health\
> entertainment\
> housing\
> school-fees\
> other

We suggest a drop down UI to display to the user.

<br />

<Callout icon="🚧" theme="warn">
  ### purposeOfRemittance is validated per corridor

  Where `purposeOfRemittance` is required, the accepted value set is **corridor-specific** — the USD/EUR set below and the Asia local-currency set are not interchangeable. The value is validated at runtime against the corridor the channel belongs to, and an invalid value is rejected with a `400 PaymentValidationError` listing the values that corridor accepts.
</Callout>

### USD/EUR

USD and EUR payments are a specific use-case where an additional `purposeOfRemittance` field is required and should be one of the following options.

| Value                    |
| ------------------------ |
| COMPUTER\_SERVICES       |
| FAMILY\_SUPPORT          |
| EDUCATION                |
| GIFT\_AND\_DONATION      |
| MEDICAL\_TREATMENT       |
| MAINTENANCE\_EXPENSES    |
| TRAVEL                   |
| SMALL\_VALUE\_REMITTANCE |
| LIBERALIZED\_REMITTANCE  |
| CONSTRUCTION\_EXPENSES   |
| HOTEL\_ACCOMMODATION     |
| ADVERTISING\_EXPENSES    |
| ADVISORY\_FEES           |
| BUSINESS\_INSURANCE      |
| INSURANCE\_CLAIMS        |
| DELIVERY\_FEES           |
| EXPORTED\_GOODS          |
| SERVICE\_CHARGES         |
| LOAN\_PAYMENT            |
| OFFICE\_EXPENSES         |
| PROPERTY\_PURCHASE       |
| PROPERTY\_RENTAL         |
| ROYALTY\_FEES            |
| SHARES\_INVESTMENT       |
| FUND\_INVESTMENT         |
| TAX\_PAYMENT             |
| TRANSPORTATION\_FEES     |
| UTILITY\_BILLS           |
| PERSONAL\_TRANSFER       |
| SALARY\_PAYMENT          |
| REWARD\_PAYMENT          |
| INFLUENCER\_PAYMENT      |
| OTHER\_FEES              |
| OTHER                    |

<br />

### Asia local-currency corridors

Sends in the Asia local currencies — Indonesia (ID/IDR), India (IN/INR), Philippines (PH/PHP), Thailand (TH/THB) and Sri Lanka (LK/LKR) — also require `purposeOfRemittance`, but accept a narrower set of values than USD/EUR sends.

| Value                         |
| ----------------------------- |
| FAMILY\_SUPPORT               |
| EDUCATION                     |
| MEDICAL\_TREATMENT            |
| GIFT\_AND\_DONATION           |
| CONSTRUCTION\_EXPENSES        |
| BUSINESS\_EXPENSES            |
| PAYMENT\_FOR\_GOODS\_SERVICES |
| TRAVEL                        |
| OTHER                         |

These corridors require additional recipient details as well. See <Anchor label="Asia Send Fields" target="_blank" href="/reference/submit-send-asia">Asia Send Fields</Anchor> on the Submit Send Request reference.