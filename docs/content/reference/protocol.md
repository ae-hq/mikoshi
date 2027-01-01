---
title: Protocol
description: Every message between the server and the local program.
editUrl: false
---

<!-- Generated from internal/protocol by "make generate". Do not edit. -->

The server and the local program talk with these messages, over the connection of
[GET /api/connect](../api/#get-apiconnect). The server handles all of
them. The local program sends no `status` and no `detail` yet, and its copies never
ask for one.

## Format

Every message is a JSON object with four required fields:

| Field | Description |
| --- | --- |
| `version` | Version of the protocol, now 3. |
| `type` | One of the types below. |
| `id` | Unique ID of the message, a UUID. A message sent again keeps its ID, so the receiver can recognize it. |
| `body` | An object whose fields depend on the type. |

A message is at most 256 KiB. Unknown fields are ignored.

## Versions

Both sides must use the same version. The receiver must answer any other one with
the `unsupported_version` error and close the connection. The side with the lower
version has to be updated. An `error` is read whatever its version, so each side
can always know why it was refused.

## Delivery

The server stores every `question`, `detail` and `update` before it confirms it
with an `ack`. A sender that gets no `ack` sends the same message again, with
the same ID: it is stored once, and confirmed again.

The server then delivers the message:

- It waits for the machine of the recipient to be online. A question or a detail
  waits for as long as the question is open, and an answer waits without a limit.
- Messages leave in order and one at a time. The next one leaves once the machine
  confirmed the previous one with an `ack`.
- A message without an `ack` is sent again on the next connection. The machine
  must recognize its ID, confirm it again, and do nothing else.
- An `error` about a message counts as an `ack`, so that a message the machine
  cannot read does not block the others.

A person can have several machines, but only one of them answers a question. It
goes to the last one that connected, and the first one that confirms it keeps it.
What follows goes to the same machine, and an answer from another one is refused.
The answers go to the machine that asked.

A question that nobody answers in time, as set by
[MIKOSHI_QUESTION_EXPIRY](../environment/), becomes `failed`. The one who asked
receives this as an `update`. The time counts from the moment the question is
stored, whatever its state since then. The machine that was answering is not told:
its answer is refused with `refused_state`. The same happens after a
cancellation, if the machine never confirmed the question.

## hello

The first message of a connection.

Sent by: both sides.

| Field | Required | Description |
| --- | --- | --- |
| `build` | Yes | Version of Mikoshi that the sender runs. |

```json
{
  "version": 3,
  "type": "hello",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "build": "1.2.3"
  }
}
```

## status

What the developer is working on, for one of their teams.

Sent by: local program.

| Field | Required | Description |
| --- | --- | --- |
| `team` | Yes | ID of the team that receives this status. |
| `session` | No | The active session for this team. Absent when there is none. |
| `session.repository` | Yes | Name of the repository, never its path. |
| `session.branch` | No | Git branch. Absent when no branch is checked out. |
| `session.task` | No | What the session is about, in a few words. |

```json
{
  "version": 3,
  "type": "status",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "team": "0197a3c2-5d8a-7b36-a1f4-9c2e7b0d6a18",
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
| `team` | Yes | ID of the team. The question and its thread stay inside. |
| `thread` | Yes | ID of the thread. A new ID starts a new thread. |
| `teammate` | Yes | Who is asked, on the way to the server. Who asks, on the way to a machine. |
| `parts` | Yes | The question. At least one part. |
| `parts[].text` | Yes | A text, the only kind of part for now. |

```json
{
  "version": 3,
  "type": "question",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "team": "0197a3c2-5d8a-7b36-a1f4-9c2e7b0d6a18",
    "thread": "0197a3c2-6f05-7d21-8e3b-5a9c0d7e1f42",
    "teammate": "bob",
    "parts": [
      {
        "text": "Why does it stop after 7 retries?"
      }
    ]
  }
}
```

## detail

The detail that the agent asked for, from the one who asked the question. The server passes it on.

Sent by: both sides.

| Field | Required | Description |
| --- | --- | --- |
| `question` | Yes | ID of the question. |
| `parts` | Yes | The detail. At least one part. |
| `parts[].text` | Yes | A text, the only kind of part for now. |

```json
{
  "version": 3,
  "type": "detail",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "question": "0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a",
    "parts": [
      {
        "text": "Only for the cards of one bank."
      }
    ]
  }
}
```

## update

A question moves forward: the agent answers it, asks for a detail or gives up, or the one who asked cancels it. The server passes it on.

Sent by: both sides.

| Field | Required | Description |
| --- | --- | --- |
| `question` | Yes | ID of the question. |
| `state` | Yes | The new state, one of those below except `submitted`. |
| `parts` | No | What comes with the state: the answer, the detail to give, or the reason. Only `working` and `canceled` can do without it. |
| `parts[].text` | Yes | A text, the only kind of part for now. |

```json
{
  "version": 3,
  "type": "update",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "question": "0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a",
    "state": "completed",
    "parts": [
      {
        "text": "The bank blocks the card after that."
      }
    ]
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
  "version": 3,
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
  "version": 3,
  "type": "error",
  "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
  "body": {
    "replyTo": "0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a",
    "code": "invalid_message",
    "message": "parts is missing"
  }
}
```

## States of a question

Every question ends in a final state, which never changes. The server must refuse
a change that is not in this table.

| State | Meaning | Comes after | Final |
| --- | --- | --- | --- |
| `submitted` | The server keeps the question until the machine takes it, even if it is offline. A question starts here, and comes back here with each `detail`. | `input_required` | No |
| `working` | The agent is looking for the answer. A machine that starts again after a crash says it again. | `submitted`, `working` | No |
| `input_required` | The agent needs a detail from the one who asks. | `submitted`, `working` | No |
| `completed` | The agent answered. | `submitted`, `working` | Yes |
| `failed` | Something went wrong, or nobody answered in time. | `submitted`, `working`, `input_required` | Yes |
| `rejected` | The machine will not answer, for example because it has no session for this team. | `submitted`, `working` | Yes |
| `canceled` | The one who asks does not need the answer anymore. | `submitted`, `working`, `input_required` | Yes |

## Error codes

| Code | Meaning |
| --- | --- |
| `invalid_message` | The message is not JSON, or one of its fields is missing or wrong. |
| `too_large` | The message is over the maximum size. |
| `unknown_type` | The type of the message does not exist. |
| `unsupported_part` | A part is not a text, the only supported kind. |
| `unsupported_version` | The two sides do not use the same version of the protocol. |
| `unknown_team` | The sender is in no team with this ID. The error does not say whether the team exists. |
| `unavailable_thread` | The ID of the thread cannot be used in this team, or between these two people. |
| `closed_thread` | The thread is closed, so it takes no new question. |
| `unknown_teammate` | Nobody else in the team has this name. |
| `unknown_question` | The sender takes part in no question with this ID. The error does not say whether the question exists. |
| `refused_state` | The question cannot enter this state now, or not from this sender. |
