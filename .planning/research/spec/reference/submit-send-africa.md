---
updatedAt: 2026-11-11T15:47:56.000Z
agentTools:
  projectIndex: https://docs.yellowcard.engineering/llms.txt
---

# Submit Send Request - Africa

Pay out to bank and mobile-money recipients in Africa.

All regions post to the same `POST /business/send` endpoint. This page lists only what applies to Africa.

<Callout icon="🚧" theme="warn">
  ### 10 minute quote expiry

  When `forceAccept` is `false`, the send is created as a quote in `pending_approval`. Accept it with [Accept Send](https://docs.yellowcard.engineering/reference/accept-send) within **10 minutes**, or the quote expires.
</Callout>

Resolve bank recipients first with [Resolve Bank Account](https://docs.yellowcard.engineering/reference/resolve-bank-account). Mobile-money payouts take a `destination.networkId` from [Get Networks](https://docs.yellowcard.engineering/reference/get-networks).

See [Africa coverage](https://docs.yellowcard.engineering/docs/africa) for supported countries and channels, and [Transaction Limits](https://docs.yellowcard.engineering/docs/api-transaction-limits) for per-transaction minimums and maximums.

# OpenAPI definition

```json
{
  "openapi": "3.0.0",
  "info": {
    "title": "Yellowcard B2B Payments API (Africa)",
    "description": "B2B Payments API for payments, collections, settlements, currency conversion and custody.\n\n## Authentication\nEvery request must be signed with your API key using the `YcHmacV1` scheme.\n\nSend two headers:\n- `X-YC-Timestamp`: current time as an ISO-8601 string (must be within 5 minutes of server time).\n- `Authorization`: `YcHmacV1 <apiKeyId>:<signature>`.\n\nThe signature is a base64 HMAC-SHA256 over the message `timestamp + path + method`, and for `POST`/`PUT` requests with a body, `+ base64(sha256(rawBody))` is appended. The HMAC secret is your API key secret.\n\n## Amounts, currencies and rates\nUSD is the API base currency: `amount` fields are USD, while `convertedAmount` and `*Local` fields are in the local currency. `rate` is expressed as local-currency units per 1 USD (e.g. 1600 NGN/USD). Supported fiat currencies include NGN, KES, GHS, ZAR, UGX, TZS, ZMW, MXN, ARS, BRL and COP; supported custody stablecoins include USDT, USDC, PYUSD and EURC.",
    "version": "2.0.0"
  },
  "servers": [
    {
      "url": "https://sandbox.api.yellowcard.io",
      "description": "Yellowcard Sandbox Server"
    }
  ],
  "tags": [
    {
      "name": "Payments"
    }
  ],
  "security": [
    {
      "YcHmacV1": []
    },
    {
      "YcTimestamp": []
    }
  ],
  "components": {
    "securitySchemes": {
      "YcHmacV1": {
        "type": "apiKey",
        "in": "header",
        "name": "Authorization",
        "description": "Format: YcHmacV1 <apiKeyId>:<signature>"
      },
      "YcTimestamp": {
        "type": "apiKey",
        "in": "header",
        "name": "X-YC-Timestamp",
        "description": "ISO-8601 request timestamp; must be within 5 minutes of server time."
      }
    }
  },
  "paths": {
    "/business/send": {
      "post": {
        "tags": [
          "Payments"
        ],
        "summary": "Submit a send",
        "operationId": "submitSend",
        "description": "Creates a payout to a bank or mobile-money recipient. Required fields vary by region (Africa, Asia, LatAm, USD).",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "sender": {
                    "type": "object",
                    "properties": {
                      "name": {
                        "type": "string",
                        "example": "Adaeze Okafor",
                        "description": "Full legal name of the sender. Required when `customerType` is `retail`."
                      },
                      "country": {
                        "type": "string",
                        "example": "NG",
                        "description": "ISO-3166 alpha-2 country code of the sender. Required when `customerType` is `retail`."
                      },
                      "phone": {
                        "type": "string",
                        "example": "+2348031234567",
                        "description": "Sender phone number in international format. Required when `customerType` is `retail` and recommended when `customerType` is `institution`."
                      },
                      "address": {
                        "type": "string",
                        "example": "14 Awolowo Road, Ikoyi, Lagos",
                        "description": "Sender address. Required when `customerType` is `retail`."
                      },
                      "dob": {
                        "type": "string",
                        "example": "05/14/1990",
                        "description": "Date of birth in MM/DD/YYYY format. Required when `customerType` is `retail`."
                      },
                      "email": {
                        "type": "string",
                        "example": "adaeze.okafor@example.com",
                        "description": "Sender email. Required when `customerType` is `retail` and recommended when `customerType` is `institution`."
                      },
                      "idNumber": {
                        "type": "string",
                        "example": "22212345678",
                        "description": "Government-issued ID number. Required when `customerType` is `retail`."
                      },
                      "idType": {
                        "type": "string",
                        "example": "BVN",
                        "description": "ID document type (e.g. BVN, NIN, PASSPORT). Required when `customerType` is `retail`."
                      },
                      "additionalIdType": {
                        "type": "string",
                        "example": "PASSPORT",
                        "description": "Second ID document type. Required together with `additionalIdNumber` for Nigerian senders."
                      },
                      "additionalIdNumber": {
                        "type": "string",
                        "example": "A01234567",
                        "description": "Second government-issued ID number. Required for Nigerian senders."
                      },
                      "businessName": {
                        "type": "string",
                        "example": "Okafor Trading Ltd",
                        "description": "Registered business name. Required when `customerType` is `institution`."
                      },
                      "businessId": {
                        "type": "string",
                        "example": "RC-1234567",
                        "description": "Business registration number. Required when `customerType` is `institution`."
                      }
                    },
                    "description": "The originating party of the payment. **Note:** `businessName` and `businessId` are required when `customerType` is `institution`."
                  },
                  "destination": {
                    "type": "object",
                    "properties": {
                      "accountName": {
                        "type": "string",
                        "example": "Chidi Okonkwo",
                        "description": "Name on the destination account."
                      },
                      "accountNumber": {
                        "type": "string",
                        "example": "0123456789",
                        "description": "Recipient account number: bank account digits, or the mobile-money MSISDN for `momo` payouts."
                      },
                      "accountType": {
                        "type": "string",
                        "enum": [
                          "bank",
                          "momo"
                        ],
                        "example": "bank",
                        "description": "Payout rail — a bank account or a mobile-money wallet."
                      },
                      "accountBank": {
                        "type": "string",
                        "example": "FIRSTBANK",
                        "description": "Destination bank code or identifier."
                      },
                      "networkId": {
                        "type": "string",
                        "example": "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55",
                        "description": "ID of the payout network (from GET /networks). Required for `momo` payouts, and as the bank code for MXN and COP."
                      }
                    },
                    "description": "The recipient of the payment. Required fields vary by payout rail and country; resolve the account with POST /details/bank or /details/momo first."
                  },
                  "channelType": {
                    "type": "string",
                    "enum": [
                      "bank",
                      "momo"
                    ],
                    "example": "bank",
                    "description": "Payout rail: `bank` or `momo` (mobile money). Required."
                  },
                  "sequenceId": {
                    "type": "string",
                    "example": "INV-2026-00042",
                    "description": "Your unique reference for this payment (idempotency key)."
                  },
                  "amount": {
                    "type": "number",
                    "minimum": 0,
                    "exclusiveMinimum": true,
                    "example": 100,
                    "description": "Value in USD. **Note:** supply either `amount` or `localAmount`, never both."
                  },
                  "localAmount": {
                    "type": "number",
                    "minimum": 0,
                    "exclusiveMinimum": true,
                    "example": 160000,
                    "description": "Value in local currency. **Note:** supply either `amount` or `localAmount`, never both."
                  },
                  "reason": {
                    "type": "string",
                    "enum": [
                      "gift",
                      "bills",
                      "groceries",
                      "travel",
                      "health",
                      "entertainment",
                      "housing",
                      "school-fees",
                      "other"
                    ],
                    "example": "bills",
                    "description": "Purpose of the payment."
                  },
                  "currency": {
                    "type": "string",
                    "example": "NGN",
                    "description": "Local currency code. Required."
                  },
                  "country": {
                    "type": "string",
                    "example": "NG",
                    "description": "ISO-3166 alpha-2 country code. Two uppercase letters. Required."
                  },
                  "customerType": {
                    "type": "string",
                    "enum": [
                      "retail",
                      "institution"
                    ],
                    "example": "retail",
                    "default": "retail",
                    "description": "Customer type: `retail` (default) or `institution`."
                  },
                  "forceAccept": {
                    "type": "boolean",
                    "example": false,
                    "description": "Auto-accept on creation, skipping manual approval. **Note:** unless `forceAccept` is true, the payment starts in `pending_approval` and must be accepted before it is processed."
                  },
                  "customerUID": {
                    "type": "string",
                    "example": "cust_84726"
                  }
                },
                "required": [
                  "sender",
                  "destination",
                  "sequenceId",
                  "reason",
                  "channelType",
                  "country",
                  "currency"
                ],
                "x-one-of": [
                  [
                    "amount",
                    "localAmount"
                  ]
                ]
              },
              "examples": {
                "nigeriaBankTransfer": {
                  "summary": "Nigeria (NGN) — bank payout",
                  "value": {
                    "sequenceId": "payment-ng-1",
                    "channelType": "bank",
                    "country": "NG",
                    "currency": "NGN",
                    "localAmount": 160000,
                    "reason": "bills",
                    "sender": {
                      "name": "Adaeze Okafor",
                      "country": "NG",
                      "phone": "+2348031234567",
                      "email": "adaeze.okafor@example.com"
                    },
                    "destination": {
                      "accountType": "bank",
                      "accountName": "Chidi Okonkwo",
                      "accountNumber": "0123456789",
                      "accountBank": "FIRSTBANK"
                    }
                  }
                },
                "ghanaMobileMoney": {
                  "summary": "Ghana (GHS) — mobile money payout",
                  "value": {
                    "sequenceId": "payment-gh-1",
                    "channelType": "momo",
                    "country": "GH",
                    "currency": "GHS",
                    "amount": 50,
                    "reason": "gift",
                    "sender": {
                      "name": "Adaeze Okafor",
                      "country": "NG",
                      "phone": "+2348031234567",
                      "email": "adaeze.okafor@example.com"
                    },
                    "destination": {
                      "accountType": "momo",
                      "accountName": "Kofi Mensah",
                      "accountNumber": "+233201234567",
                      "networkId": "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55"
                    }
                  }
                }
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "Payment created",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "id": {
                      "type": "string",
                      "example": "ba7d68a4-9fab-51f7-b56c-985d335bd709",
                      "description": "Unique payment identifier (UUID)."
                    },
                    "channelId": {
                      "type": "string",
                      "example": "05ec29bc-a6c0-4045-8ef1-8701fa991d12",
                      "description": "Payout channel used (from GET /channels)."
                    },
                    "channelType": {
                      "type": "string",
                      "enum": [
                        "p2p",
                        "eft",
                        "momo",
                        "bank",
                        "card",
                        "yellowCardPin",
                        "p2pmomo",
                        "highvolumeotc"
                      ],
                      "example": "bank",
                      "description": "Payout rail type of the channel used."
                    },
                    "partnerId": {
                      "type": "string",
                      "example": "00e9b0ed-5391-4cbe-a372-ae30836519f3",
                      "description": "The partner that owns the payment."
                    },
                    "currency": {
                      "type": "string",
                      "example": "NGN",
                      "description": "Local currency of the payout."
                    },
                    "country": {
                      "type": "string",
                      "example": "NG"
                    },
                    "amount": {
                      "type": "number",
                      "example": 100,
                      "description": "Transaction value in USD (the API base currency)."
                    },
                    "convertedAmount": {
                      "type": "number",
                      "example": 160000,
                      "description": "Payout value in local currency (amount × rate)."
                    },
                    "rate": {
                      "type": "number",
                      "example": 1600,
                      "description": "Local-currency units per 1 USD applied to this payment."
                    },
                    "sender": {
                      "type": "object",
                      "properties": {
                        "name": {
                          "type": "string",
                          "example": "Adaeze Okafor",
                          "description": "Full legal name of the sender."
                        },
                        "country": {
                          "type": "string",
                          "example": "NG",
                          "description": "ISO-3166 alpha-2 country code of the sender."
                        },
                        "phone": {
                          "type": "string",
                          "example": "+2348031234567",
                          "description": "Sender phone number in international format."
                        },
                        "address": {
                          "type": "string",
                          "example": "14 Awolowo Road, Ikoyi, Lagos"
                        },
                        "dob": {
                          "type": "string",
                          "example": "05/14/1990",
                          "description": "Date of birth in MM/DD/YYYY format."
                        },
                        "email": {
                          "type": "string",
                          "example": "adaeze.okafor@example.com"
                        },
                        "idNumber": {
                          "type": "string",
                          "example": "22212345678",
                          "description": "Government-issued ID number."
                        },
                        "idType": {
                          "type": "string",
                          "example": "BVN",
                          "description": "ID document type (e.g. BVN, NIN, PASSPORT)."
                        },
                        "additionalIdNumber": {
                          "type": "string",
                          "example": "A01234567"
                        },
                        "additionalIdType": {
                          "type": "string",
                          "example": "PASSPORT"
                        },
                        "businessName": {
                          "type": "string",
                          "example": "Okafor Trading Ltd",
                          "description": "Registered business name when the sender is an institution."
                        },
                        "businessId": {
                          "type": "string",
                          "example": "RC-1234567",
                          "description": "Business registration number."
                        },
                        "verifiableCredentials": {
                          "type": "object",
                          "properties": {},
                          "additionalProperties": true,
                          "description": "Optional verifiable-credentials payload used for tbDEX flows."
                        },
                        "alias": {
                          "type": "string",
                          "example": "adaeze"
                        }
                      },
                      "description": "The originating party of a transaction. For institutional customers, populate businessName and businessId."
                    },
                    "destination": {
                      "type": "object",
                      "properties": {
                        "accountNumber": {
                          "type": "string",
                          "example": "0123456789",
                          "description": "Recipient account number: bank account digits, or the mobile-money MSISDN for momo payouts."
                        },
                        "accountType": {
                          "type": "string",
                          "enum": [
                            "bank",
                            "momo"
                          ],
                          "example": "bank",
                          "description": "Payout rail — a bank account or a mobile-money wallet."
                        },
                        "accountBank": {
                          "type": "string",
                          "example": "FIRSTBANK",
                          "description": "Destination bank code or identifier."
                        },
                        "networkId": {
                          "type": "string",
                          "example": "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55",
                          "description": "ID of the payout network (from GET /networks)."
                        },
                        "networkName": {
                          "type": "string",
                          "example": "First Bank of Nigeria"
                        },
                        "country": {
                          "type": "string",
                          "example": "NG"
                        },
                        "accountName": {
                          "type": "string",
                          "example": "Chidi Okonkwo",
                          "description": "Name on the destination account."
                        },
                        "phoneNumber": {
                          "type": "string",
                          "example": "+2348039876543"
                        },
                        "branch": {
                          "type": "string",
                          "example": "Ikeja"
                        },
                        "branchCode": {
                          "type": "string",
                          "example": "011"
                        },
                        "swiftCode": {
                          "type": "string",
                          "example": "FBNINGLA",
                          "description": "Bank branch identifier. SWIFT/BIC for international bank payouts; required for IN (the IFSC code, e.g. SBIN0001234) and LK (the bank branch code)."
                        },
                        "routingNumber": {
                          "type": "string",
                          "example": "021000021",
                          "description": "US ABA routing number (USD destinations)."
                        },
                        "firstName": {
                          "type": "string",
                          "example": "Chidi"
                        },
                        "lastName": {
                          "type": "string",
                          "example": "Okonkwo"
                        },
                        "email": {
                          "type": "string",
                          "example": "chidi.okonkwo@example.com"
                        },
                        "phone": {
                          "type": "string",
                          "example": "+2348039876543"
                        },
                        "businessName": {
                          "type": "string",
                          "example": "Okonkwo Imports Ltd"
                        },
                        "businessId": {
                          "type": "string",
                          "example": "RC-7654321"
                        },
                        "businessAddress": {
                          "type": "string",
                          "example": "5 Marina Street, Lagos Island, Lagos"
                        },
                        "documentReferenceNumber": {
                          "type": "string",
                          "example": "INV-2026-00042"
                        },
                        "taxId": {
                          "type": "string",
                          "example": "1234567890"
                        },
                        "bankAccountType": {
                          "type": "string",
                          "example": "SAVINGS",
                          "description": "Bank account category: SAVINGS, CHECKING, DEPOSIT or OTHERS."
                        },
                        "outboundTransactionType": {
                          "type": "string",
                          "example": "B2B"
                        },
                        "city": {
                          "type": "string",
                          "example": "Lagos",
                          "description": "Recipient city. Required for the ID, IN, PH, TH and LK corridors; for IN and ID only letters, numbers and spaces are accepted."
                        },
                        "address": {
                          "type": "string",
                          "example": "5 Marina Street",
                          "description": "Recipient street address. Required for the ID, IN, PH, TH and LK corridors; for IN only letters, numbers and spaces are accepted."
                        },
                        "state": {
                          "type": "string",
                          "example": "Lagos",
                          "description": "Recipient state or province. Required for the PH corridor."
                        },
                        "postalCode": {
                          "type": "string",
                          "example": "101001",
                          "description": "Recipient postal/zip code. Required for PH; optional for ID, IN, TH and LK, where it is forwarded to the payout provider when supplied."
                        },
                        "memo": {
                          "type": "string",
                          "example": "Invoice 42 settlement"
                        },
                        "sortCode": {
                          "type": "string",
                          "example": "04-00-04",
                          "description": "UK-style sort code where applicable."
                        },
                        "bankName": {
                          "type": "string",
                          "example": "First Bank of Nigeria"
                        },
                        "bankAddress": {
                          "type": "string",
                          "example": "35 Marina, Lagos"
                        },
                        "bankCity": {
                          "type": "string",
                          "example": "Lagos"
                        },
                        "bankPostalCode": {
                          "type": "string",
                          "example": "101001"
                        },
                        "bankCountry": {
                          "type": "string",
                          "example": "NG"
                        },
                        "pixKeyType": {
                          "type": "string",
                          "enum": [
                            "CPF",
                            "CNPJ",
                            "EMAIL",
                            "PHONE",
                            "RANDOM_KEY"
                          ],
                          "example": "CPF",
                          "description": "Brazilian PIX key type (BRL payouts)."
                        },
                        "idType": {
                          "type": "string",
                          "example": "PASSPORT",
                          "description": "Recipient KYC document type. Required for Indonesia, India, the Philippines, Thailand and Sri Lanka, where it must be one of PASSPORT, NATIONAL_ID, DRIVERS_LICENSE, TAX_ID, VOTER_ID or OTHER."
                        },
                        "idNumber": {
                          "type": "string",
                          "example": "1032456789",
                          "description": "Number of the recipient's identification document, matching idType. Required for the ID, IN, PH, TH and LK corridors."
                        },
                        "occupation": {
                          "type": "string",
                          "example": "Merchant",
                          "description": "Recipient occupation. Required for the ID, IN, PH, TH and LK corridors, where it must be one of EMPLOYEE, SELF_EMPLOYED, STUDENT, RETIRED, UNEMPLOYED, HOUSEWIFE or OTHER."
                        }
                      },
                      "description": "The recipient of a payment. Required fields vary by payout rail and country; resolve the account with POST /details/bank or /details/momo first."
                    },
                    "sequenceId": {
                      "type": "string",
                      "example": "INV-2026-00042",
                      "description": "Partner-supplied idempotency key for the payment."
                    },
                    "reason": {
                      "type": "string",
                      "enum": [
                        "gift",
                        "bills",
                        "groceries",
                        "travel",
                        "health",
                        "entertainment",
                        "housing",
                        "school-fees",
                        "other"
                      ],
                      "example": "bills",
                      "description": "Purpose of the payment, echoed from the request."
                    },
                    "sessionId": {
                      "type": "string",
                      "example": "sess_9f2c1a",
                      "description": "Provider settlement session reference, when available."
                    },
                    "createdAt": {
                      "type": "string",
                      "format": "date-time",
                      "example": "2026-04-12T09:15:30.000Z"
                    },
                    "updatedAt": {
                      "type": "string",
                      "format": "date-time",
                      "example": "2026-04-12T09:16:02.000Z"
                    },
                    "expiresAt": {
                      "type": "string",
                      "format": "date-time",
                      "example": "2026-04-12T09:45:30.000Z"
                    },
                    "status": {
                      "type": "string",
                      "enum": [
                        "pre_created",
                        "created",
                        "pending_approval",
                        "pending_kyc",
                        "process",
                        "processing",
                        "pending",
                        "pending_refund",
                        "pending_liquidity",
                        "pending_provider",
                        "pending_provider_liquidity",
                        "refund_processing",
                        "complete",
                        "expired",
                        "failed",
                        "denied",
                        "refunded",
                        "cancelled",
                        "rejected",
                        "refund_failed",
                        "pending_settlement",
                        "pending_confirmation",
                        "pending_hash_confirmation",
                        "hash_confirmation_received",
                        "settlement_pending",
                        "settlement_processing",
                        "settlement_complete",
                        "settlement_failed",
                        "pending_document",
                        "document_completed"
                      ],
                      "example": "complete",
                      "description": "Lifecycle state. Typical send flow: created → pending_approval → processing → pending_liquidity → pending_provider → complete."
                    },
                    "serviceFeeAmountUSD": {
                      "type": "number",
                      "example": 1.5,
                      "description": "Yellowcard platform fee in USD."
                    },
                    "serviceFeeAmountLocal": {
                      "type": "number",
                      "example": 2400
                    },
                    "networkFeeAmountUSD": {
                      "type": "number",
                      "example": 0.25,
                      "description": "Payment-rail/network fee in USD."
                    },
                    "networkFeeAmountLocal": {
                      "type": "number",
                      "example": 400
                    },
                    "partnerFeeAmountUSD": {
                      "type": "number",
                      "example": 0.5,
                      "description": "Partner markup fee in USD."
                    },
                    "partnerFeeAmountLocal": {
                      "type": "number",
                      "example": 800
                    },
                    "forceAccept": {
                      "type": "boolean",
                      "example": false,
                      "description": "When true, the payment auto-accepts on creation, skipping the manual approval step."
                    },
                    "directSettlement": {
                      "type": "boolean",
                      "example": false,
                      "description": "When true, the partner settles the crypto leg via settlementInfo rather than drawing from their fiat balance."
                    },
                    "fiatSettlement": {
                      "type": "boolean",
                      "example": false,
                      "description": "True when this payment is the disbursement leg of a fiat-to-fiat settlement."
                    },
                    "settlementInfo": {
                      "type": "object",
                      "properties": {
                        "senderAddress": {
                          "type": "string",
                          "example": "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E"
                        },
                        "senderAddresses": {
                          "type": "array",
                          "items": {
                            "type": "string"
                          }
                        },
                        "refundAddress": {
                          "type": "string",
                          "example": "TQ5NMqJjxvhjEqZ3S8f8k2W7cVn4bXpLmR"
                        },
                        "walletAddress": {
                          "type": "string",
                          "example": "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E",
                          "description": "Yellowcard-controlled address the partner sends crypto to for a direct settlement."
                        },
                        "cryptoCurrency": {
                          "type": "string",
                          "enum": [
                            "USDT",
                            "USDC",
                            "PYUSD",
                            "RLUSD",
                            "EURC",
                            "ETH"
                          ],
                          "example": "USDT"
                        },
                        "cryptoNetwork": {
                          "type": "string",
                          "enum": [
                            "TRC20",
                            "ERC20",
                            "BASE",
                            "POLYGON",
                            "SOL",
                            "XLM",
                            "BTC",
                            "TON",
                            "XRP",
                            "CELO",
                            "AVAX",
                            "ADA",
                            "APTOS"
                          ],
                          "example": "TRC20"
                        },
                        "cryptoAmount": {
                          "type": "number",
                          "example": 100.5
                        },
                        "cryptoUSDRate": {
                          "type": "number",
                          "example": 1,
                          "description": "Crypto-to-USD rate applied."
                        },
                        "originalQuoteUSD": {
                          "type": "number",
                          "example": 100
                        },
                        "originalQuoteCrypto": {
                          "type": "number",
                          "example": 100.5
                        },
                        "expiresAt": {
                          "type": "string",
                          "format": "date-time",
                          "example": "2026-04-12T09:30:00.000Z"
                        },
                        "transactionHash": {
                          "type": "string",
                          "example": "0x2f1a9c8e4b7d6a5f0c3e2d1b8a9f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1a09"
                        },
                        "transactionHashes": {
                          "type": "array",
                          "items": {
                            "type": "string"
                          }
                        },
                        "refundTransactionHash": {
                          "type": "string"
                        },
                        "refundSettlementId": {
                          "type": "string",
                          "example": "b3f1c2a4-8d7e-4f2a-9c1b-2e5d6a7f8b90"
                        },
                        "refundStatus": {
                          "type": "string",
                          "example": "complete"
                        },
                        "lnInvoice": {
                          "type": "string",
                          "description": "Lightning Network invoice, when the settlement rail is BTC Lightning."
                        },
                        "cryptoLocalRate": {
                          "type": "number",
                          "example": 1600
                        },
                        "sourceVaultId": {
                          "type": "string",
                          "example": "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45",
                          "description": "Custody vault the crypto leg is debited from when the disbursement uses direct settlement, instead of the partner fiat balance."
                        },
                        "refundToSourceAddress": {
                          "type": "boolean",
                          "example": true
                        },
                        "refundWalletTag": {
                          "type": "string"
                        }
                      },
                      "description": "Crypto settlement details for the transaction. Present when directSettlement is used."
                    },
                    "fiatWallet": {
                      "type": "string",
                      "example": "NGN",
                      "description": "The partner fiat wallet funding this payment."
                    },
                    "errorCode": {
                      "type": "string",
                      "enum": [
                        "EXPIRED",
                        "INVALID_RECIPIENT",
                        "VALIDATION_FAILED",
                        "INVALID_NETWORK",
                        "INVALID_CURRENCY",
                        "INSUFFICIENT_BALANCE",
                        "REFUSED",
                        "GATEWAY_TIMEOUT",
                        "PROVIDER_ERROR",
                        "POSSIBLE_DUPLICATE",
                        "NEGATIVE_CRYPTO_AMOUNT",
                        "FRAUD_CHECK",
                        "NAME_MISMATCH",
                        "OTHER_ERROR",
                        "RECEIVE_AMOUNT_MISMATCH",
                        "REFUNDED",
                        "REFUND_FAILED",
                        "SERVICE_UNAVAILABLE"
                      ],
                      "example": "PROVIDER_ERROR",
                      "description": "Failure reason, present when status is failed/denied."
                    },
                    "metaData": {
                      "type": "object",
                      "properties": {
                        "isHighVolume": {
                          "type": "boolean",
                          "example": false
                        },
                        "multisigEnabled": {
                          "type": "boolean",
                          "example": false
                        }
                      },
                      "additionalProperties": true,
                      "description": "Partner-visible metadata. Internal pricing keys are stripped from responses."
                    },
                    "customerUID": {
                      "type": "string",
                      "example": "cust_84726",
                      "description": "Partner-supplied identifier for their end customer."
                    },
                    "purposeOfRemittance": {
                      "type": "string",
                      "example": "BUSINESS_EXPENSES",
                      "description": "Provider-specific remittance purpose (e.g. FAMILY_SUPPORT, EDUCATION, MEDICAL_TREATMENT, BUSINESS_EXPENSES, TRAVEL)."
                    },
                    "identificationType": {
                      "type": "string",
                      "example": "cc",
                      "description": "Recipient KYC document type (LatAm payouts)."
                    },
                    "identificationNumber": {
                      "type": "string",
                      "example": "1032456789"
                    },
                    "cuit": {
                      "type": "string",
                      "example": "20123456789",
                      "description": "Argentine tax ID (CUIT/CUIL) for ARS payouts."
                    },
                    "documentRequired": {
                      "type": "boolean",
                      "example": false
                    },
                    "documentSource": {
                      "type": "string",
                      "enum": [
                        "GENERATED",
                        "PARTNER_UPLOADED"
                      ],
                      "example": "PARTNER_UPLOADED"
                    },
                    "generatedDocumentId": {
                      "type": "string"
                    },
                    "totalCryptoReceived": {
                      "type": "number",
                      "example": 100.5
                    },
                    "fiatReceived": {
                      "type": "number",
                      "example": 160000,
                      "description": "Local-currency amount received; populated on the submit-payment response."
                    }
                  },
                  "description": "A payment (send) request. The apiKey field and internal pricing metadata are stripped from responses.",
                  "example": {
                    "id": "ba7d68a4-9fab-51f7-b56c-985d335bd709",
                    "channelId": "05ec29bc-a6c0-4045-8ef1-8701fa991d12",
                    "partnerId": "00e9b0ed-5391-4cbe-a372-ae30836519f3",
                    "currency": "NGN",
                    "country": "NG",
                    "amount": 100,
                    "convertedAmount": 160000,
                    "rate": 1600,
                    "sequenceId": "INV-2026-00042",
                    "status": "complete",
                    "createdAt": "2026-04-12T09:15:30.000Z",
                    "updatedAt": "2026-04-12T09:16:02.000Z",
                    "destination": {
                      "accountNumber": "0123456789",
                      "accountType": "bank",
                      "accountBank": "FIRSTBANK",
                      "accountName": "Chidi Okonkwo",
                      "country": "NG"
                    },
                    "serviceFeeAmountUSD": 1.5,
                    "serviceFeeAmountLocal": 2400,
                    "partnerFeeAmountUSD": 0.5,
                    "partnerFeeAmountLocal": 800
                  }
                },
                "examples": {
                  "southAfrica": {
                    "summary": "South Africa (ZAR) — bank payout",
                    "value": {
                      "customerUID": "UUID-sandbox-customer",
                      "forceAccept": true,
                      "reason": "other",
                      "partnerId": "0ea80c7f-a083-4fa1-a911-bab6ed0ce362",
                      "fiatWallet": "USD",
                      "settlementInfo": {},
                      "directSettlement": false,
                      "fiatSettlement": false,
                      "partnerFeeAmountUSD": 0,
                      "partnerFeeAmountLocal": 0,
                      "totalCryptoReceived": 0,
                      "status": "created",
                      "amount": 100,
                      "country": "ZA",
                      "currency": "ZAR",
                      "destination": {
                        "accountName": "Successful Sandbox Customer",
                        "accountNumber": "111111111",
                        "accountType": "bank",
                        "networkId": "7c56fe9b-e36f-4c0b-9baa-d734b8633dff",
                        "networkName": "Absa Bank"
                      },
                      "sender": {
                        "address": "Nairobi",
                        "country": "KE",
                        "dob": "01/01/1990",
                        "email": "sandbox@example.com",
                        "idNumber": "11111111",
                        "idType": "passport",
                        "name": "Successful Sandbox Customer",
                        "phone": "+254111111111"
                      },
                      "sequenceId": "1578ee81-d593-4ed5-8727-2604b2403028-0006",
                      "channelId": "b3c6151a-6076-47af-920f-5aff74bb906e",
                      "id": "7f3a8749-1fea-5c35-8c59-29ea8bccf7f9",
                      "convertedAmount": 1674,
                      "rate": 16.74,
                      "expiresAt": "2026-11-10T15:45:24.309Z",
                      "documentRequired": false,
                      "serviceFeeAmountUSD": 1.19,
                      "serviceFeeAmountLocal": 20,
                      "createdAt": "2026-11-10T15:35:24.310Z",
                      "updatedAt": "2026-11-10T15:35:24.310Z"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Bad Request",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "code": {
                      "type": "string",
                      "example": "ValidationError"
                    },
                    "message": {
                      "type": "string",
                      "example": "invalid request parameters"
                    }
                  }
                }
              }
            }
          },
          "401": {
            "description": "Unauthorized",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "code": {
                      "type": "string",
                      "example": "AuthenticationError"
                    },
                    "message": {
                      "type": "string",
                      "example": "invalid apiKey signature combination"
                    }
                  }
                }
              }
            }
          },
          "500": {
            "description": "Internal Server Error",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "code": {
                      "type": "string",
                      "example": "InternalServerError"
                    },
                    "message": {
                      "type": "string",
                      "example": "something went wrong"
                    }
                  }
                }
              }
            }
          }
        },
        "x-contract-note": "channelType, country and currency are documented as required and channelId is no longer documented. Runtime behaviour is unchanged: requests that send channelId instead of channelType are still accepted."
      }
    }
  }
}
```