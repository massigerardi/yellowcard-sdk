---
updatedAt: 2025-12-02T15:23:12.000Z
agentTools:
  projectIndex: https://docs.yellowcard.engineering/llms.txt
---

# Errors

The Yellow Card API returns clear, structured error responses to help you quickly diagnose issues during integration or in production. Errors follow a consistent format and include an HTTP status code, an Internal error code and a descriptive message.  Use this section as a reference when handling errors.

API error's are returned with the following schema.

```json
{
    "code": "The error code",
    "message": "The error message"
}
```

Code: A machine-readable Yellow Card error code.\
Message: Human-readable explanation of the error.

***

**Authentication Errors**

| Code                | HTTP Status | Description                                                       |
| :------------------ | :---------- | :---------------------------------------------------------------- |
| AuthenticationError | 401         | Invalid API key or Signature; authentication failed.              |
| PermissionError     | 403         | API key lacks the required permission for the requested endpoint. |

<br />

**Request Validation Errors**

<Table align={["left","left","left"]}>
  <thead>
    <tr>
      <th>
        Code
      </th>

      <th>
        HTTP Status
      </th>

      <th>
        Description
      </th>
    </tr>
  </thead>

  <tbody>
    <tr>
      <td>
        PaymentValidationError
      </td>

      <td>
        400
      </td>

      <td>
        Invalid request payload (e.g. missing required fields or metadata)
        In particular this can occur if full KYC/metadata is required but not provided.
      </td>
    </tr>

    <tr>
      <td>
        InvalidRequestBody
      </td>

      <td>
        400
      </td>

      <td>
        Returned when an invalid body is passed in resolve bank Account API
      </td>
    </tr>

    <tr>
      <td>
        InvalidPhoneNumberFormat
      </td>

      <td>
        400
      </td>

      <td>
        Phone number in the request is not in international format (e.g. missing “+234” prefix)
      </td>
    </tr>

    <tr>
      <td>
        ResolveAccountError
      </td>

      <td>
        400
      </td>

      <td>
        Failed to resolve the bank account number (no match for the provided bank account number on the selected bank)
      </td>
    </tr>
  </tbody>
</Table>

<br />

**Transaction Errors**

| Code                    | HTTP Status | Description                                                                                                    |
| :---------------------- | :---------- | :------------------------------------------------------------------------------------------------------------- |
| PaymentExpired          | 400         | On approve or Deny. (payment request has expired)                                                              |
| PaymentInvalidState     | 400         | Payment is in an invalid state for the requested operation                                                     |
| PaymentNotFound         | 404         | The payment with the given id does not exist.                                                                  |
| CollectionNotFoundError | 404         | Failed to resolve the bank account number (no match for the provided bank account number on the selected bank) |

<br />

<br />