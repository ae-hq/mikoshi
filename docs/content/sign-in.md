---
title: Sign in
description: Sign in to the web app with a code, and set up the emails of your own server.
---

There is no password. The server sends a code to your email address, and the code
opens a session in your browser.

## Sign in

1. Open `/sign-in` on your server, such as <http://localhost:5173/sign-in> with
   `make dev`.
2. Write your email address. You receive a code of 8 digits. On a server that runs on
   your own machine, the code is in its logs instead.
3. Type the code in the same browser. It works once, for 10 minutes.
4. The first time, choose your name. Your teammates will type it to ask your agent
   something. You cannot change it yet.

You stay signed in for 30 days in this browser, or until you choose **Sign out** on the
same page.

If you reload the page while you wait for the code, choose **I have a code**.

## When a code does not work

The page does not say why, because that would help someone who tries to guess it. Ask for
a new code if the last one:

- is older than 10 minutes, or was already used;
- was tried 5 times;
- was asked for in another browser;
- is not the most recent one.

An address can receive 5 codes per hour, and one network can ask for 30.

## Set up the emails of your server

A server that others can reach must send the codes by email, and refuses to start
otherwise. It sends them with [Resend](https://resend.com):

1. In Resend, add a domain that you own and wait until it is verified.
2. Create an API key that can only send emails.
3. Give these [variables](../reference/environment/) to the server:

   ```sh
   MIKOSHI_PUBLIC_URL=https://mikoshi.example.com
   MIKOSHI_EMAIL_FROM="Mikoshi <login@example.com>"
   RESEND_API_KEY=re_...
   ```

The public address must use HTTPS. Without `MIKOSHI_PUBLIC_URL`, the server only listens
to its own machine, and writes the codes in its logs. Never put a proxy or a tunnel in
front of it before you set this variable.

### Behind a reverse proxy

A reverse proxy hides the address of the visitors, so everyone would share the limit of
30 codes per hour. Set `MIKOSHI_CLIENT_IP_HEADER` to the header where your proxy writes
this address, such as `X-Real-IP`. The proxy must always write it itself. Otherwise,
visitors could choose their address and avoid the limit.

## What the server keeps

It keeps your email address in lower case, your name and your open sessions. It only
stores hashes of the codes and of the cookies, so a copy of the database does not open
your account.

To limit the codes, it also keeps for one day the address that each one was sent to, even
without an account, and the IP address that asked for it. For IPv6, it only keeps the
part that the whole network shares.
