---
title: Quickstart
description: Run @Human with Docker Compose and sign in as the administrator.
---

# Quickstart

Run @Human on your machine with Docker and sign in as the administrator. It
takes about five minutes.

You need [Docker](https://docs.docker.com/get-docker/) with Compose.

## 1. Start @Human

Save this as `docker-compose.yml` in an empty folder, or
[download it](/docker-compose.yml).

<<< @/public/docker-compose.yml{yaml}

In the same folder, make the secret that signs everyone's sign-in tokens. It
goes in a `.env` file, which Compose reads on its own:

```sh
echo "AUTH_JWT_SECRET=$(openssl rand -hex 64)" > .env
```

Keep the file: the same secret keeps people signed in when the container is
recreated. Without it Compose stops with
`required variable AUTH_JWT_SECRET is missing a value`, and the server refuses
to start on a secret copied from an example.

Then start it:

```sh
docker compose up -d
```

The first start creates the database and takes a minute. Once
`docker compose ps` reports the `human` service as healthy, open
[http://localhost:8080](http://localhost:8080).

::: tip What is in the file
One container runs the @Human server and serves the web app, another runs
PostgreSQL, and a third, Corredor, runs automation scripts. Files people upload
are kept in the `data` volume. Every setting is an
[environment variable](/reference/environment).
:::

::: tip Automation scripts
Corredor loads scripts from the `scripts` folder next to
`docker-compose.yml`. Put each extension in its own folder, with its scripts
under `server-scripts/` and `client-scripts/`:

```txt
scripts/
  my-extension/
    server-scripts/
    client-scripts/
```

Copy the folder there with `git clone`, `rsync` or anything else, then run
`docker compose restart corredor` to load the changes. When an extension has a
`package.json`, Corredor installs its dependencies with npm as it starts.
:::

## 2. Create your account

Choose **Create a new account**. **The first account on a new
instance becomes the administrator.** It gets every administrative role, so use
an address you control.

There is no email server in this setup, so your address is confirmed straight
away. To send email, set the [`SMTP_*`](/reference/environment#email-sending)
variables.

## 3. Look around

<Screenshot name="home" alt="The home screen after signing in" />

After you sign in, the home screen shows three columns: the **Menu** of apps,
the **Assistant** for chatting with agents, and your **Notifications**. A new
instance lists these apps:

| App                  | What it is for                                                   |
| -------------------- | ---------------------------------------------------------------- |
| **Namespaces**       | Build apps: data models, pages and charts                        |
| **Automation (TAQ)** | Automations that react to events, run on schedules or on demand  |
| **Agentic**          | AI agents, their models, tools and access                        |
| **Chatbot**          | Chatbots for your website, and the inbox for their conversations |
| **Projects**         | Group related resources into one governed unit                   |
| **Admin Area**       | Users, roles, permissions and system settings                    |

[The platform](/platform/) describes each of them.

## Database and server

@Human runs on PostgreSQL, as in the file above. PostgreSQL is the one
database @Human supports; MySQL and SQL Server are not. Without
[`DB_DSN`](/reference/environment#DB_DSN) the server starts on an in-memory
SQLite database, which keeps nothing when the server stops; use it only to try
@Human out on your own machine.

Run one @Human server per database. Do not start a second `human` container,
or a second server anywhere else, on the same database, and do not run several
behind a load balancer. The server does not check for a second one, so keeping
to one is up to you.

An install is either a new one on an empty database, as on this page, or an
upgrade of a Corteza installation on PostgreSQL: see
[Upgrading from Corteza](/upgrading/corteza).

## Behind a reverse proxy

The setup above has no proxy: @Human sees each visitor's own address. When
you put a reverse proxy in front of it (nginx, Caddy, Traefik, a load
balancer), every request reaches @Human from the proxy, so name the proxy in
`HTTP_TRUSTED_PROXIES`, as IP addresses or CIDR ranges separated by commas:

```yaml
human:
  environment:
    # The proxy's address; on a Compose network, the network's range
    HTTP_TRUSTED_PROXIES: 172.16.0.0/12
```

On a request from a named proxy, @Human reads the visitor's address from the
`X-Forwarded-For` header: the right-most entry that is not itself a named
proxy, so an address the visitor wrote into the header is never used. The
proxy has to add the visitor's address to that header. Caddy and Traefik do it
on their own; nginx needs
`proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;`.
`X-Real-IP`, `True-Client-IP` and `Forwarded` are not read.

Until the proxy is named, no forwarded header is believed and every visitor has
the proxy's address. The per-address limits on
[chatbot widget sessions](/platform/chatbots) and public application links then
count all visitors as one, and the event log records the proxy's address for
every action. The server says which it is doing in a line it logs as it
starts.

## Stop or reset

```sh
docker compose down      # stop; your data is kept
docker compose down -v   # stop and delete all data
```

## Next steps

- [Core concepts](./concepts): the vocabulary the rest of the docs use.
- [How building works](./building): how data, pages, automation and agents fit
  together.
- [Environment variables](/reference/environment): everything the server can be
  configured with.
