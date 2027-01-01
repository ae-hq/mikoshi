---
title: HTTP API
description: Every HTTP endpoint of the Mikoshi server.
editUrl: false
---

<!-- Generated from internal/server by "make generate". Do not edit. -->

## GET /healthz

Reports that the server is up. Used by the hosting platform.

Example response:

```json
{
  "status": "ok"
}
```

## GET /version

Returns the version and commit of the running server.

Example response:

```json
{
  "version": "1.2.3",
  "commit": "0123456789abcdef0123456789abcdef01234567"
}
```

## GET /api/connect

Opens the WebSocket that keeps a machine online.

The request must carry the token of the machine in one `Authorization: Bearer`
header. Any other place is ignored, because addresses end up in logs. Outside
your own machine, always connect over TLS.

| Status | Meaning |
| --- | --- |
| 101 | The machine is online. |
| 400 | The token is valid, but the WebSocket request is malformed. |
| 401 | The token is missing, unknown or revoked. The response does not say which. |
| 403 | The request comes from a web page of another site. |
| 426 | The token is valid, but the request does not open a WebSocket. |
| 503 | The server is stopping, or cannot check the token. Try again later. |

Both sides then exchange the messages of the [protocol](../protocol/). The server
says `hello`, stores the questions and what follows them, and
[delivers them](../protocol/#delivery). It checks the team of a `status`, but
does nothing with it yet.

A machine belongs to a person, and one connection serves all their teams. Each
message that names a team is refused unless the person is in it at that moment.

Every 30 seconds, the server sends a ping, waits at most 10 seconds for a sign of
life, and checks the token again. A machine that disappears is therefore offline
after 40 seconds at most, unless the server is still busy with the messages that
it sent before. It has up to 42 more seconds while a large message is on its way to
it, which is enough at 8 KiB per second. A machine has one connection at a time: a
new one replaces the previous one.

When the server decides to close the connection, it gives one of these codes. A
machine that is silent, too slow to read, or that breaks the rules of WebSocket
is cut off without one of them.

| Code | Meaning |
| --- | --- |
| 1001 | The server is stopping. Connect again later. |
| 1009 | A message is over the maximum size. |
| 1013 | The token could not be checked for 2 minutes, or a message could not be checked. Connect again later. |
| 4401 | The token was revoked. Connecting again is useless. |
| 4409 | The same machine opened another connection. |
| 4426 | The version of the protocol is not supported. |

## GET /api/teams

Lists the teams of the owner of a machine.

The request must carry the token of the machine, like
[GET /api/connect](#get-apiconnect). It answers 401 when the token is missing,
unknown or revoked, and 503 when the server cannot read the database.

Two teams can have the same name, so only the ID identifies one.

Example response:

```json
{
  "teams": [
    {
      "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
      "name": "Payments"
    }
  ]
}
```

## GET /api/teams/{team}/teammates

Lists the other people of a team.

The request must carry the token of the machine, like
[GET /api/teams](#get-apiteams), and has the same errors. It answers 404 when the owner
of the machine is not in this team, or when there is no such team.

Someone is online when one of their machines is connected. The owner of the machine is
not in the list.

Example response:

```json
{
  "teammates": [
    {
      "username": "bob",
      "online": true
    },
    {
      "username": "carol",
      "online": false
    }
  ]
}
```

## GET /api/teams/{team}/threads/{thread}

Returns the messages of a thread to one of its two people.

The request must carry the token of the machine, like
[GET /api/teams](#get-apiteams), and has the same errors. It answers 404 when the thread
does not exist, belongs to another team, or is between two other people.

It returns the last 10 messages, the oldest first. When `more` is true, ask for the ones
before them with `?before=<ID of the oldest message>`. An ID that is not in the thread
answers 404. The `state` of the thread is the one
of its last question, and the one of a message is what the message changed. A message
without `from` comes from the server, which ended the question.

Example response:

```json
{
  "id": "0197a3c4-1b7e-7d02-9a51-c04b8e6f2d17",
  "teammate": "bob",
  "state": "completed",
  "closed": false,
  "messages": [
    {
      "id": "0197a3c4-1b7e-7d02-9a51-c04b8e6f2d18",
      "question": "0197a3c4-1b7e-7d02-9a51-c04b8e6f2d18",
      "from": "alice",
      "state": "submitted",
      "parts": [
        {
          "text": "Why 7 retries?"
        }
      ],
      "at": "2026-12-31T09:00:00Z"
    },
    {
      "id": "0197a3c4-5e90-7a3b-8c66-1f2d7b9e4a05",
      "question": "0197a3c4-1b7e-7d02-9a51-c04b8e6f2d18",
      "from": "bob",
      "state": "completed",
      "parts": [
        {
          "text": "The bank asks for it."
        }
      ],
      "at": "2026-12-31T09:00:20Z"
    }
  ],
  "more": false
}
```

## POST /api/teams/{team}/threads/{thread}/close

Closes a thread, for one of its two people.

It returns the thread and has the same errors as
[GET /api/teams/{team}/threads/{thread}](#get-apiteamsteamthreadsthread). A closed thread
refuses new questions. The ones that it already has can still be answered, and both people
can still read it. Closing it again changes nothing.

## POST /api/sign-in

Sends a sign-in code to an email address.

The body is JSON: `{"email": "ada@example.com"}`. The server sends a code of 8
digits to this address, and gives a cookie to the browser. The code works for 10 minutes,
5 times at most, and only with this cookie.

| Status | Meaning |
| --- | --- |
| 204 | The code is on its way. The answer is the same when the address has no account. |
| 400 | This is not an email address. |
| 403 | The request comes from a web page of another site. |
| 415 | The body is not JSON. |
| 429 | In the last hour, this address received 5 codes, or this network asked for 30. |
| 502 | The email cannot be sent. Try again later. |
| 503 | The server cannot use the database. Try again later. |

## POST /api/sign-in/code

Signs in with a code.

The body is JSON: `{"code": "12345678"}`. With the cookie of
[POST /api/sign-in](#post-apisign-in), the right code opens a session for 30 days, in
another cookie that scripts cannot read.

It returns `{"username": "ada"}`, or `{}` when the address has no account yet. The person
then has 30 minutes to choose a name with [POST /api/sign-in/name](#post-apisign-inname).

It answers 403 when the code is wrong, expired, already used, tried too many times or
asked for by another browser, without saying which one it is.

## POST /api/sign-in/name

Creates the account of a newcomer.

The body is JSON: `{"username": "ada"}`. It comes after the right code of an address
without an account, in the same browser. It creates the account, opens its session, and
returns the name.

A name has 1 to 32 letters without accents, digits, `-` or `_`, and starts with a letter or a
digit. Teammates use it to ask something. It answers 400 when the name is not valid, 403
without the right code, and 409 when someone has this name, even with other capitals.

## GET /api/me

Says who is signed in.

It reads the cookie of the session, and answers 401 when there is none, or when it
expired.

Example response:

```json
{
  "username": "ada"
}
```

## POST /api/sign-out

Ends the session of the browser.

It answers 204, even without a session. The cookie stops working everywhere, because the
server forgets it.
