---
title: Protocol
description: Every message between the server and the local program.
editUrl: false
---

<!-- Generated from internal/protocol by "make generate". Do not edit. -->

The server and the local program talk with these messages, over the connection of
[GET /api/connect](../api/#get-apiconnect). For now, the server only sends
`hello` and `error`, and the local program does not exist yet.

## Format

Every message is a JSON object with four required fields:

| Field | Description |
| --- | --- |
| `version` | Version of the protocol, now 1. |
| `type` | One of the types below. |
| `id` | Unique ID of the message, a UUID. A message sent again keeps its ID, so the receiver can recognize it. |
| `body` | An object whose fields depend on the type. |

A message is at most 256 KiB. Unknown fields are ignored.

## Versions

Both sides must use the same version. The receiver must answer any other one with
the `unsupported_version` error and close the connection. The side with the lower
version has to be updated. An `error` is read whatever its version, so each side
can always know why it was refused.

## hello

The first message of a connection.

Sent by: both sides.

| Field | Required | Description |
| --- | --- | --- |
| `build` | Yes | Version of Mikoshi that the sender runs. |

```json
{
  "version": 1,
  "type": "hello",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "build": "1.2.3"
  }
}
```

## status

What the developer is working on.

Sent by: local program.

| Field | Required | Description |
| --- | --- | --- |
| `session` | No | The active session. Absent when there is none. |
| `session.repository` | Yes | Name of the repository, never its path. |
| `session.branch` | No | Git branch. Absent when no branch is checked out. |
| `session.task` | No | What the session is about, in a few words. |

```json
{
  "version": 1,
  "type": "status",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "session": {
      "repository": "payments",
      "branch": "fix/retries",
      "task": "Stop charging a card twice"
    }
  }
}
```

## question

A question for the agent of a teammate. The server passes it on.

Sent by: both sides.

| Field | Required | Description |
| --- | --- | --- |
| `thread` | Yes | ID of the thread. A new ID starts a new thread. |
| `teammate` | Yes | Who is asked, on the way to the server. Who asks, on the way to a machine. |
| `text` | Yes | The question. |

```json
{
  "version": 1,
  "type": "question",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "thread": "0197a3c2-6f05-7d21-8e3b-5a9c0d7e1f42",
    "teammate": "bob",
    "text": "Why does it stop after 7 retries?"
  }
}
```

## answer

The answer to a question. The server passes it on.

Sent by: both sides.

| Field | Required | Description |
| --- | --- | --- |
| `replyTo` | Yes | ID of the question. |
| `text` | Yes | The answer. |

```json
{
  "version": 1,
  "type": "answer",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "replyTo": "0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a",
    "text": "The bank blocks the card after that."
  }
}
```

## ack

Confirms that a message was received, so that the sender can stop sending it again.

Sent by: both sides.

| Field | Required | Description |
| --- | --- | --- |
| `replyTo` | Yes | ID of the message. |

```json
{
  "version": 1,
  "type": "ack",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "replyTo": "0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a"
  }
}
```

## error

Says that a message was refused, and why. An error never gets an error in return.

Sent by: both sides.

| Field | Required | Description |
| --- | --- | --- |
| `replyTo` | No | ID of the refused message. Absent when it could not be read. |
| `code` | Yes | What went wrong, for a program. The receiver must accept a code it does not know. |
| `message` | Yes | What went wrong, for a person. |

```json
{
  "version": 1,
  "type": "error",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "replyTo": "0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a",
    "code": "invalid_message",
    "message": "text is missing"
  }
}
```

## Error codes

| Code | Meaning |
| --- | --- |
| `invalid_message` | The message is not JSON, or one of its fields is missing or wrong. |
| `too_large` | The message is over the maximum size. |
| `unknown_type` | The type of the message does not exist. |
| `unsupported_version` | The two sides do not use the same version of the protocol. |
