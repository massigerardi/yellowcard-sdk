---
updatedAt: 2026-11-10T10:22:25.000Z
agentTools:
  projectIndex: https://docs.yellowcard.engineering/llms.txt
---

# Making a Send

A comprehensive guide for building an effortless user experience to enable you to send local fiat to your customers.

<br />

# Send Steps & API Overview

A user journey guide for making a send to your customers, including the API reference at the right time.

<Image align="center" width="550px" src="https://files.readme.io/1d1708bc059815197a9c3541c98c2985692ddcd3961463868ddf39e6b6ba0b63-image.png" />

<br />

<Table align={["left","left","left","left","left"]}>
  <thead>
    <tr>
      <th>
        API reference
      </th>

      <th>
        What's returned from the API
      </th>

      <th>
        User journey step
      </th>

      <th>
        What to show on the UX
      </th>

      <th>
        What to ask the user for
      </th>
    </tr>
  </thead>

  <tbody>
    <tr>
      <td>
        1. Retrieve [Get Channels](https://docs.yellowcard.engineering/reference/get-channels)

        <br />

        <br />
      </td>

      <td>
        A list of available payment channels for the given country including limits
      </td>

      <td>
        User chooses a preferred payment channel
      </td>

      <td>
        List of payment channels available to them eg: Bank Transfer, mobile money, P2P transfer
      </td>

      <td>
        Their preference of payment method
      </td>
    </tr>

    <tr>
      <td>
        2. [Get Rates](https://docs.yellowcard.engineering/reference/get-rates)

        <br />

        <br />
      </td>

      <td>
        * Limits for a given payment channel
        * Rate of USD/ Fiat currency conversion
      </td>

      <td>
        User confirms amount to be paid out to them
      </td>

      <td>
        Confirmation of amount user to receive
      </td>

      <td>
        Confirmation
      </td>
    </tr>

    <tr>
      <td>
        3. [Get Networks](https://docs.yellowcard.engineering/reference/get-networks)

           Reason for sending = [Payment Reasons](https://docs.yellowcard.engineering/docs/payment-reasons-api#/)

        <br />

        <br />
      </td>

      <td>
        A list of available networks (i.e Bank or Mobile Money)

        Payment Reasons - Pre-defined list of reasons to select.
      </td>

      <td>
        Enter receiving details & reason for sending
      </td>

      <td>
        * Bank transfer/ P2P
          * Bank name (Select the bank of the beneficiary)
          * Account holder name
          * Account number
        * Mobile Money
          * First name
          * Last name
          * Mobile number (code +string)
          * Mobile provider
      </td>

      <td>
        Please provide account details and select the reason for sending:
      </td>
    </tr>

    <tr>
      <td>
        4. [Submit Send Request](https://docs.yellowcard.engineering/reference/submit-send-africa)

        <br />

        <br />
      </td>

      <td>
        A quote to make the send
      </td>

      <td>
        Confirm send amount & details
      </td>

      <td>
        Show Transaction details including:

        * Payment Channel
        * Payment Network
        * Recipient details entered
        * Total amount
        * Rate
        * Ability to confirm or cancel.
      </td>

      <td>
        To confirm or cancel the requested transaction.
      </td>
    </tr>

    <tr>
      <td>
        5. [Accept Send Request](https://docs.yellowcard.engineering/reference/accept-send)

           [Deny Send Request](https://docs.yellowcard.engineering/reference/deny-send)
      </td>

      <td>
        Confirmation or cancellation of the transaction
      </td>

      <td>
        End of flow confirmation
      </td>

      <td>
        Confirmation the send is being processed / cancelled
      </td>

      <td>
        n/a
      </td>
    </tr>

    <tr>
      <td>
        6. n/a  
           [Webhooks](https://docs.yellowcard.engineering/docs/webhooks-api#/) to determine status of transaction
      </td>

      <td>
        n/a
      </td>

      <td>
        Customer receives local fiat in bank account or mobile wallet.
      </td>

      <td>
        n/a
      </td>

      <td>
        n/a
      </td>
    </tr>

    <tr>
      <td>
        7. [Lookup Send](https://docs.yellowcard.engineering/reference/get-send)

        <br />

        <br />
      </td>

      <td>
        Information about a specific send
      </td>

      <td>
        Retrieve information about a specific send
      </td>

      <td>
        View transaction details
      </td>

      <td>
        View transaction details
      </td>
    </tr>
  </tbody>
</Table>

To get started, open the recipe below:

<Recipe slug="submit-your-first-payment-request" title="Submit your first Send Request" />

<br />

## Making a send in Latin America

Outbound sends to Latin America follow the same steps above and support MXN (Mexico via SPEI), BRL (Brazil via PIX), COP (Colombia), and ARS (Argentina). For COP and ARS, standard local bank account details apply.

<Recipe slug="recipe-title" title="Submit your first  Send Request in Latin America" />

<br />

## Making a send in Asia

Outbound sends to Asia in local currency follow the same steps above and support IDR (Indonesia), INR (India), PHP (Philippines), THB (Thailand) and LKR (Sri Lanka), all via local bank transfer.

All five corridors require additional recipient details on top of the standard request body:

| Field               | Location     | Description                                                 |
| ------------------- | ------------ | ----------------------------------------------------------- |
| city                | destination  | Recipient city                                              |
| address             | destination  | Recipient street address                                    |
| idType              | destination  | Recipient ID document type (e.g. `NATIONAL_ID`, `PASSPORT`) |
| idNumber            | destination  | Number of the document named in `idType`                    |
| occupation          | destination  | Recipient occupation (e.g. `EMPLOYEE`, `SELF_EMPLOYED`)     |
| purposeOfRemittance | request root | Purpose of the remittance                                   |

Per corridor, in addition to the six fields above:

| Corridor                 | Additional fields                              |
| ------------------------ | ---------------------------------------------- |
| **Indonesia (ID/IDR)**   | None                                           |
| **India (IN/INR)**       | `destination.swiftCode` — the IFSC code        |
| **Philippines (PH/PHP)** | `destination.state`, `destination.postalCode`  |
| **Thailand (TH/THB)**    | None                                           |
| **Sri Lanka (LK/LKR)**   | `destination.swiftCode` — the bank branch code |

Full field notes and accepted enum values are on the <Anchor label="Submit Send Request" target="_blank" href="https://docs.yellowcard.engineering/reference/submit-send-africa">Submit Send Request</Anchor> reference, and per-corridor request examples are in the recipe below. Per-transaction limits are on the <Anchor label="Transaction Limits" target="_blank" href="https://docs.yellowcard.engineering/docs/api-transaction-limits">Transaction Limits</Anchor> page.

<Recipe slug="submit-your-first-payment-request-in-asia" title="Submit your first Send Request in Asia" />

<br />

## Making a USD/EUR send

Making a USD/EUR send in select Asian, European, African, and South American countries follows the steps outlined in the recipe below. The request body contains fields that are specific to USD/EUR payments.

<Recipe slug="submit-your-first-usdeur-send-request" title="Submit your first USD/EUR Send Request" />

<br />

### Required Fields

#### All Countries

The following fields are required on every USD/EUR send, regardless of country.

**Top-level request:**

| Field               | Type   | Description                                                                                                                                      |
| ------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| customerType        | string | Must be "institution"                                                                                                                            |
| purposeOfRemittance | string | See <Anchor label="Payment Reasons" target="_blank" href="https://docs.yellowcard.engineering/docs/payment-reasons-api">Payment Reasons</Anchor> |

<br />

**Sender object:**

| Field        | Type   | Description                        |
| ------------ | ------ | ---------------------------------- |
| businessName | string | Legal name of the sending business |
| businessId   | string | Business registration or tax ID    |

<br />

**Destination object:**

| Field                   | Type   | Description                                     |
| ----------------------- | ------ | ----------------------------------------------- |
| accountName             | string | Name of the account holder                      |
| accountNumber           | string | Bank account number                             |
| accountType             | string | Must be "bank"                                  |
| networkId               | string | YC network ID for the receiving bank            |
| businessName            | string | Legal name of the receiving business            |
| documentReferenceNumber | string | Reference document number (e.g. invoice number) |

***

#### Country-Specific Fields

***

**France (FR) — EUR**

| Field         | Location    | Description                                             |
| ------------- | ----------- | ------------------------------------------------------- |
| accountNumber | destination | Must be a valid IBAN (e.g. FR7630006000011234567890189) |

***

**Cambodia (KH) — USD**

| Field           | Location    | Description                            |
| --------------- | ----------- | -------------------------------------- |
| businessAddress | destination | Full business address of the recipient |

***

**Sri Lanka (LK)— USD**

| Field       | Location    | Description                                    |
| ----------- | ----------- | ---------------------------------------------- |
| phoneNumber | destination | Recipient phone number in international format |
| businessId  | destination | Business registration ID of the recipient      |

***

**Ecuador (EC)— USD**

| Field           | Location    | Description                                               |
| --------------- | ----------- | --------------------------------------------------------- |
| phoneNumber     | destination | Recipient phone number in international format            |
| taxId           | destination | Recipient tax identification number                       |
| bankAccountType | destination | Account type ("SAVINGS", "CHECKING", "DEPOSIT", "OTHERS") |

<br />

<br />

<br />

<br />