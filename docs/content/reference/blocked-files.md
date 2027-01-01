---
title: Blocked files
description: What a copy of a session can never read, and how to add your own files.
editUrl: false
---

<!-- Generated from internal/agent/privacy by "make generate". Do not edit. -->

A copy of a session only reads the folder of that session. In this folder, the files
below stay blocked, whatever the question says. Claude Code applies these rules
itself, to its Read, Grep and Glob tools. They are not instructions that a question
could change. Nothing sends questions to a copy yet.

## Always blocked

A name matches at any depth and in any letter case. When it is the name of a folder,
everything in it is blocked. A `*` stands for any part of a name, and a `**` for any
number of folders.

| Kind | Files |
| --- | --- |
| Environment | `.env`, `.env*`, `*.env`, `*.env.*`, `.dev.vars`, `.dev.vars.*`, `local.settings.json` |
| Private keys | `*.pem`, `*.key`, `*.p8`, `*.p12`, `*.pkcs12`, `*.pfx`, `*.ppk`, `*.jks`, `*.keystore`, `*.kdb`, `*.kdbx`, `id_rsa*`, `id_dsa*`, `id_ecdsa*`, `id_ed25519*`, `.ssh`, `.gnupg`, `*.ovpn`, `key.properties`, `keystore.properties` |
| Cloud and infrastructure | `.aws`, `*accessKeys.csv`, `rootkey.csv`, `.azure`, `.config/gcloud`, `application_default_credentials.json`, `*service-account*.json`, `*service_account*.json`, `*serviceaccount*.json`, `*firebase-adminsdk*.json`, `client_secret*.json`, `.kube`, `kubeconfig`, `kubeconfig.yaml`, `kubeconfig.yml`, `*.kubeconfig`, `.docker/config.json`, `.dockercfg`, `.s3cfg`, `.boto`, `*.tfstate`, `*.tfstate.*`, `*.tfvars`, `*.tfvars.json`, `.terraformrc`, `terraform.rc`, `credentials.tfrc.json`, `.vault-token`, `.vault_pass*`, `.databrickscfg`, `rclone.conf` |
| Package managers | `.npmrc`, `.yarnrc`, `.yarnrc.yml`, `.pypirc`, `pip.conf`, `.gem/credentials`, `.bundle/config`, `.cargo/credentials`, `.cargo/credentials.toml`, `.m2/settings.xml`, `nuget.config`, `.composer/auth.json`, `.gradle/gradle.properties` |
| Accounts and passwords | `.netrc`, `_netrc`, `.git-credentials`, `.git/**/config`, `.config/git/credentials`, `.config/gh`, `.htpasswd`, `.pgpass`, `.my.cnf`, `credentials.json`, `credentials.yml`, `credentials.yaml`, `credentials.toml`, `credentials.csv`, `secret.json`, `secret.yml`, `secret.yaml`, `secrets.json`, `secrets.yml`, `secrets.yaml`, `secrets.toml`, `wp-config.php`, `.sentryclirc`, `kaggle.json` |
| Agents | `.credentials.json`, `.claude.json`, `.claude/settings.local.json`, `.codex/auth.json`, `.gemini/oauth_creds.json`, `.mcp.json`, `.mikoshi` |

An example without any secret, such as `.env.example`, is blocked too.

A symbolic link that leads to a blocked file or out of the folder is refused, and so
is a path that leaves the folder with `..`.

## Add your own files

Write a `.mikoshiignore` file at the root of the project, with one pattern per line:

```text
# Contracts with the banks
contracts/
/config/production.yml
*.sqlite
```

- A pattern without a slash, or with only one at its end, matches at any depth. The
  others start from the folder of the file. Claude Code may also block the same name
  deeper in the project when a pattern is a single name, such as `/contracts`.
- Blocking a folder blocks everything in it.
- Only `*`, `**` and `?` are special, and `**` must be alone between two slashes. Write
  `?` in place of a bracket, a brace, a parenthesis, a colon or a backslash.
- Nothing can unblock a file: a name that starts with `!` is an error.
- The file must be a text in UTF-8, of 16 KiB at most.
- The files in the folder of the session and in all the folders above it count. One in a
  subfolder does not.

When a line is not understood, no copy starts, because ignoring it would show the
files that it hides.

## What this does not protect

- **What the session has already read.** A copy knows everything its session knows. If
  the session has read a blocked file, the copy can repeat it without opening
  anything. The [filter of secrets](../secret-filter/) exists for this.
- **A secret in another file**, such as a key written in the code.
- **The same content under another name**: a copy of a blocked file, a hard link to it,
  or an ordinary file that a blocked link such as `.env` leads to.
