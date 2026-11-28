# Auth API

- [Overview](#overview)
- [Architecture](#architecture)
- [Development](#development)
- [Env](#env)

## Overview
Auth-API is the service responsible for storing users and their sessions.  The userID/userLogin pair is permanently assigned to the user and remains unchanged across game sessions.

## Architecture
Top level architecture is present on the diagram. 
![architecture](docs/architecture.jpg)
Alongside its public HTTP server, bridge-api exposes an internal gRPC server that will not be accessible outside the k8s cluster. Other services consume business logic from bridge-api over gRPC, as it is the master service for this functionality.

## Development
To start working with the server, set up the Postgres database by applying migrations from [galaxy-empire-team/migrations](https://github.com/galaxy-empire-team/migrations). After installing the migrations, launch the project using the variables listed below.

Once the server is running, you can explore its API using the provided [galaxy-empire-team/bruno-collection](https://github.com/galaxy-empire-team/bruno-collection).

## Env
An example of environment variables required by an API:
```
APP_LOG_LEVEL=info
APP_LOG_FORMAT=json

# PG_HOST=
# PG_PORT=
# PG_USERNAME=
# PG_PASSWORD=
# PG_DB_NAME=

SERVER_ENDPOINT=:8003

CYPHER_PRIVATE_KEY=
```