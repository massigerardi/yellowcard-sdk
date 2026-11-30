---
updatedAt: 2026-11-11T07:52:11.000Z
agentTools:
  projectIndex: https://docs.yellowcard.engineering/llms.txt
---

# Sandbox Testing

A quick guide on how to complete an end-to-end test in the sandbox environment

The sandbox environment is where you can test payment flows without conducting real money movements. We've made end to end testing easy in the sandbox environment using test account numbers.
You can use a success account number to get a `complete` status on your receive/send while a failure account results in a `failed` status.

### Test account numbers

* success bank account number - 1111111111
* failure account number - 0000000000
* success mobile money account number - +\{countryCode}1111111111. e.g. +2341111111111
* failure mobile money account number - +\{countryCode}0000000000. e.g. +2340000000000

### Send

Here's an example of what your destination object will look like for a bank send request `failed` simulation

```json
"destination": {  
    "accountName": "Regina Phalenge",  
    "accountNumber": "0000000000",  
    "accountType": "bank",  
    "networkId": "5f1af11b-305f-4420-8fce-65ed2725a409"  
 }
```

### Receive

Here's an example of what your source object will look like for a Mobile Money receive request `complete` simulation

```json
"source": {
  "accountNumber": "+2341111111111",
  "accountType": "momo",
  "networkId": "20823163-f55c-4fa5-8cdb-d59c5289a137"
}
```

<br />

## Simulating Crypto Send Transactions (Success & Failure)

To simulate **successful** and **failed** crypto send transactions in the sandbox use the following guide.
This applies to **B2B API&#x20;**`directSettlement` transactions. To simulate a specific result, set the **receiving address** on the transaction to one of the sandbox simulation addresses below.

<Callout icon="⚠️" theme="warn">
  #### These addresses are **sandbox-only**. Do **not** use them on mainnet or with real funds.
</Callout>

***

### Sandbox Simulation Addresses

#### ✅ Success Addresses

Use one of these receiving addresses to simulate a **successful** crypto send:

* **ERC20:** `0xde0B295669a9FD93d5F28D9Ec85E40f4cb697BAe`
* **TRON:** `TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t`
* **BTC:** `bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq`
* **SOLANA:** `So11111111111111111111111111111111111111112`
* **LIGHTNING:** `SuccessfulbtcLightningNetworkssssss`&#x20;
* **POLYGON:** `0x1AF3F329e8BE154074D8769D1FFa4eE058B1DBc3`

Here's an example of what your settlementInfo object will look like for a receive request `settlement_complete` simulation

```json
"settlementInfo": {
    "walletAddress": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
    "cryptoCurrency": "USDT",
    "cryptoNetwork": "TRC20"
  }
```

#### ❌ Failure Addresses

Use one of these receiving addresses to simulate a **failed** crypto send:

* **ERC20:** `0x742d35Cc6634C0532925a3b844Bc454e4438f44e`
* **TRON:** `TFvde3D6NQrjXrjqUsdwLTCvVhdPDYEBRV`
* **BTC:** `bc1qf2kdgu2vlctqlnlxk4smkxd68grl5q2we8dzfd`
* **SOLANA:** `Vote111111111111111111111111111111111111111`
* **LIGHTNING:** `FailbtcLightningNetworkffffff`&#x20;
* **POLYGON:** `0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174`

Here's an example of what your settlementInfo object will look like for a receive request `failed` simulation

```json
"settlementInfo": {
    "walletAddress": "TFvde3D6NQrjXrjqUsdwLTCvVhdPDYEBRV",
    "cryptoCurrency": "USDT",
    "cryptoNetwork": "TRC20"
  }
```

####

## 💰 Simulating Crypto Receive Transactions (Success & Failure)

You can simulate **crypto receive** outcomes in the sandbox — this determines whether the crypto portion of a  **B2B API&#x20;**`directSettlement` transaction succeeds or fails.

These simulations are based on the **sender or user name** provided in the request or KYC data.

***

#### ✅ Simulating a Successful Receive

To simulate a **successful** crypto receive:

* For **B2B API&#x20;**`directSettlement` transactions:
  Include `Successful` anywhere in the sender’s name.

<br />

#### ❌ Simulating a Failed Receive

To simulate a **failed** crypto receive in the sandbox:

* For **B2B API&#x20;**`directSettlement` transactions:
  Include `Failure` anywhere in the sender’s name.

<br />

## Simulating Refunds (Success & Failure)

You can simulate the full refund lifecycle in the sandbox, for both fiat refunds on receives and crypto refunds on `directSettlement` sends. The outcome is controlled by a marker in a party's name:

| Marker          | Refund outcome | Webhook events                                           |
| :-------------- | :------------- | :------------------------------------------------------- |
| `RefundSuccess` | Successful     | `pending_refund` → `refund_processing` → `refunded`      |
| `RefundFailure` | Failed         | `pending_refund` → `refund_processing` → `refund_failed` |

* Include the marker anywhere in the `name` or `businessName` of the relevant party, e.g. `Ken RefundSuccess Adams`.
* Markers are **case-sensitive**: `refundsuccess` will not trigger a simulation.
* If both markers are present, `RefundFailure` takes precedence.
* Without a marker, refunds follow the normal sandbox flow and may be routed for manual handling instead of completing automatically.

***

### Receive Refunds (Fiat)

Put the marker in the receive's **`recipient`** name.

1. Submit a receive with a success source account number (e.g. `1111111111`) and the marker in `recipient.name` or `recipient.businessName`.
2. Wait for the receive to reach `complete`.
3. Call the [Refund a receive](https://docs.yellowcard.engineering/reference/refund-receive) endpoint: `POST /business/receive/{id}/refund`.
4. You'll receive the `pending_refund` and `refund_processing` webhooks, followed by `refunded` (with `RefundSuccess`) or `refund_failed` (with `RefundFailure`).

Here's an example of what your `recipient` object will look like for a successful refund simulation:

```json
"recipient": {
    "name": "Ken RefundSuccess Adams",
    "country": "NG",
    "address": "Lagos, Nigeria",
    "dob": "01/01/1990",
    "email": "ken.adams@example.com",
    "idNumber": "1234567890",
    "idType": "NIN"
}
```

<Callout icon="📘" theme="info">
  In the sandbox, a simulated `RefundFailure` moves straight to `refund_failed`. It is not retried 5 times as it would be in production.
</Callout>

***

### Send Refunds (Crypto, `directSettlement`)

For `directSettlement` sends, the crypto you sent is refunded if the fiat payout fails. Put the marker in the send's **`sender`** name, and combine it with the existing crypto receive and payout simulations to get the send into `pending_refund`:

1. Submit a `directSettlement` send with:
   * `sender.name` containing both `Successful` and the refund marker, e.g. `Ken Successful RefundSuccess`. `Successful` simulates the crypto being received, so you don't need to send any crypto.
   * A failure destination account number (e.g. `0000000000`), so the payout fails.
2. The payout fails and the send moves to `pending_refund`.
3. A refund is created automatically. You'll receive the `refund_processing` webhook, followed by `refunded` (with `RefundSuccess`) or `refund_failed` (with `RefundFailure`).

Here's an example of the `sender` and `destination` objects for a failed refund simulation:

```json
"sender": {
    "name": "Ken Successful RefundFailure",
    "country": "NG",
    "address": "Lagos, Nigeria",
    "dob": "01/01/1990",
    "email": "ken.adams@example.com",
    "idNumber": "1234567890",
    "idType": "NIN"
},
"destination": {
    "accountName": "Ken Adams",
    "accountNumber": "0000000000",
    "accountType": "bank",
    "networkId": "5f1af11b-305f-4420-8fce-65ed2725a409"
}
```

Notes:

* In the sandbox, the full quoted crypto amount is refunded, and the refund is sent to the sandbox simulation address for the network rather than your `refundAddress` or `senderAddress`. Your refund address is left unchanged on the transaction.
* Refund simulation is available on ERC20 and other EVM networks, TRON, BTC, Lightning, Solana, Stellar and Polygon. On other networks, the refund follows the normal sandbox flow.