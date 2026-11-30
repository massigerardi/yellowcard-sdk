---
updatedAt: 2026-09-23T12:26:36.000Z
agentTools:
  projectIndex: https://docs.yellowcard.engineering/llms.txt
---

# Get Transaction by ID

Retrieves a custody send by transaction ID or sequence ID.

# OpenAPI definition

```json
{
  "openapi": "3.0.0",
  "info": {
    "title": "Yellowcard B2B Payments API",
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
      "name": "Custody · Sends"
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
  "paths": {
    "/business/sends/{id}": {
      "get": {
        "tags": [
          "Custody · Sends"
        ],
        "summary": "Get a send transaction",
        "operationId": "getCustodySend",
        "description": "Retrieves a custody send by transaction ID or sequence ID.",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "description": "Transaction ID or sequence ID",
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Successful response",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "id": {
                      "type": "string",
                      "example": "c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34",
                      "description": "Unique custody transaction identifier (UUID)."
                    },
                    "sequenceId": {
                      "type": "string",
                      "example": "send-2026-000123",
                      "description": "Partner-supplied idempotency key."
                    },
                    "partnerId": {
                      "type": "string",
                      "example": "00e9b0ed-5391-4cbe-a372-ae30836519f3"
                    },
                    "endUserId": {
                      "type": "string",
                      "example": "end-user-4471",
                      "description": "Partner-supplied end-user ID; defaults to partnerId when omitted."
                    },
                    "amount": {
                      "type": "number",
                      "example": 250.5
                    },
                    "networkFee": {
                      "type": "number",
                      "example": 1.2,
                      "description": "On-chain gas cost deducted, in the network native asset."
                    },
                    "token": {
                      "type": "string",
                      "example": "USDT_TRC20",
                      "description": "Asset as CURRENCY_NETWORK."
                    },
                    "currency": {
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
                    "network": {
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
                    "type": {
                      "type": "string",
                      "enum": [
                        "send",
                        "receive"
                      ],
                      "example": "send"
                    },
                    "destinationType": {
                      "type": "string",
                      "enum": [
                        "INTERNAL",
                        "EXTERNAL",
                        "USD_BALANCE"
                      ],
                      "example": "EXTERNAL",
                      "description": "INTERNAL = vault-to-vault; EXTERNAL = off-platform address (triggers travel-rule checks); USD_BALANCE = settle into the partner USD balance."
                    },
                    "status": {
                      "type": "string",
                      "enum": [
                        "created",
                        "processing",
                        "complete",
                        "failed"
                      ],
                      "example": "complete"
                    },
                    "createdAt": {
                      "type": "string",
                      "format": "date-time",
                      "example": "2026-04-12T11:00:00.000Z"
                    },
                    "updatedAt": {
                      "type": "string",
                      "format": "date-time",
                      "example": "2026-04-12T11:01:12.000Z"
                    },
                    "externalId": {
                      "type": "string",
                      "example": "a1b2c3d4-0000-1111-2222-333344445555",
                      "description": "Custody provider transaction reference."
                    },
                    "transactionHash": {
                      "type": "string",
                      "example": "3c9e5a2f8b7d6a5f0c3e2d1b8a9f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1a09"
                    },
                    "destinationAddress": {
                      "type": "string",
                      "example": "0x742d35Cc6634C0532925a3b844Bc454e4438f44e"
                    },
                    "destinationTag": {
                      "type": "string",
                      "example": "1290478",
                      "description": "Memo/tag required for memo networks (XRP/XLM/TON)."
                    },
                    "destinationVaultId": {
                      "type": "string",
                      "example": "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45"
                    },
                    "sourceAddress": {
                      "type": "string",
                      "example": "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E"
                    },
                    "sourceVaultId": {
                      "type": "string",
                      "example": "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45"
                    },
                    "error": {
                      "type": "string"
                    },
                    "countryCode": {
                      "type": "string",
                      "example": "NG",
                      "description": "ISO-2 country code; required for EXTERNAL sends."
                    },
                    "travelRuleData": {
                      "type": "object",
                      "properties": {},
                      "additionalProperties": true,
                      "description": "Counterparty KYC fields; required for EXTERNAL sends."
                    }
                  },
                  "description": "A custody (crypto) send or receive transaction."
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
        }
      }
    }
  },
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
  }
}
```