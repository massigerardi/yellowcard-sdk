---
updatedAt: 2026-09-29T15:00:36.000Z
agentTools:
  projectIndex: https://docs.yellowcard.engineering/llms.txt
---

# Events

Events for the lifecycle of a payment

<Table align={["left","left"]}>
  <thead>
    <tr>
      <th style={{ textAlign: "left" }}>
        Event
      </th>

      <th style={{ textAlign: "left" }}>
        Description
      </th>
    </tr>
  </thead>

  <tbody>
    <tr>
      <td style={{ textAlign: "left" }}>
        CREATED
      </td>

      <td style={{ textAlign: "left" }}>
        Sends / Receive request has been submitted and is undergoing initial validation. It will automatically be moved to **PENDING_APPROVAL**. No action needed.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        PENDING_APPROVAL
      </td>

      <td style={{ textAlign: "left" }}>
        Sends / Receive request is pending action from client to accept/deny the returned request. If denied, payment will be marked as **FAILED**. If request is not acted upon within 5m (_10m in sandbox environment)_, the transaction will be marked as **EXPIRED**
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        PROCESS
      </td>

      <td style={{ textAlign: "left" }}>
        Sends / Receive has been accepted and put up for processing, where we do some final checks on the transaction. This typically lasts a second, before being updated to **PROCESSING**
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        PROCESSING
      </td>

      <td style={{ textAlign: "left" }}>
        Sends / Receive is being broadcasted on the selected channel, on successful broadcast transaction will be marked as **PENDING**, otherwise it will retry until it goes through or eventually mark itself as **FAILED**.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        PENDING_LIQUIDITY
      </td>

      <td style={{ textAlign: "left" }}>
        Send has not been accepted for processing yet, due to low balance on your account, once balance top-up is complete, payment is automatically moved to **PROCESSING**, if not it moves to **FAILED** state after 2 hours in this state.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        PENDING
      </td>

      <td style={{ textAlign: "left" }}>
        Sends / Receive is no longer an internal Yellow Card transaction, has been broadcasted on the channel, and is awaiting results to finalize.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        PENDING_SETTLEMENT
      </td>

      <td style={{ textAlign: "left" }}>
        Awaiting crypto payment receipt from sender (Convert Currency Send flows)
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        PENDING_CONFIRMATION
      </td>

      <td style={{ textAlign: "left" }}>
        Crypto payment detected and being processed; confirming receipt and validating amount
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        SETTLEMENT_PENDING
      </td>

      <td style={{ textAlign: "left" }}>
        Settlement record created and queued for processing (Convert Currency Receive)
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        SETTLEMENT_PROCESSING
      </td>

      <td style={{ textAlign: "left" }}>
        Settlement is actively being processed; crypto conversion/transfer in progress
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        SETTLEMENT_COMPLETE
      </td>

      <td style={{ textAlign: "left" }}>
        Settlement successfully completed; crypto has been sent to the specified wallet address
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        COMPLETE
      </td>

      <td style={{ textAlign: "left" }}>
        Sends / Receive has succeeded on sending to the destination and is at the end state.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        FAILED
      </td>

      <td style={{ textAlign: "left" }}>
        Sends / Receive has failed on sending to the destination and is at the end state.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        PENDING_REFUND
      </td>

      <td style={{ textAlign: "left" }}>
        Receive refund request is received and is queued for processing.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        REFUND_PROCESSING
      </td>

      <td style={{ textAlign: "left" }}>
        Receive refund request is being processed, waiting for feedback from payment provider.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        REFUND_FAILED
      </td>

      <td style={{ textAlign: "left" }}>
        We’ve tried to refund the receive 5 times and it failed from provider's end, advisable  
        to resend a refund request after a few hours.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        REFUNDED
      </td>

      <td style={{ textAlign: "left" }}>
        Receive refund is complete, refund has been received by the customer.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        CANCELLED
      </td>

      <td style={{ textAlign: "left" }}>
        Receive request has been cancelled and would be refunded if we  
        receive payment for the receive.
      </td>
    </tr>

    <tr>
      <td style={{ textAlign: "left" }}>
        EXPIRED
      </td>

      <td style={{ textAlign: "left" }}>
        Sends / Receive was not accepted/denied within expiry timeframe and is at the end state.
      </td>
    </tr>
  </tbody>
</Table>