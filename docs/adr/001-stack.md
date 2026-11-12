# 001:   Technical-Stack

## Status:
Accepted (12.Nov.2026)

## Context
"Building a Web Application which showcases the Earth, Sattelites and Space-stations.
Goal is to Learn clean Product creation and production ready development. Focus lies heavily on 
DevOps/backend. The Project should then be able to be implemented onto a 'homeserver' and maintain
Stability."

## Decisions
- Backend:  Go
- Frontend: TypeScript, Vite, globe.gl
- Runtime: Docker, nginx with https
- No Database in v1

## Rationale
- *Go:* It compiles to a single static binary, which keeps container
  images small and deployment simple. It is the standard language for
  cloud tooling (Docker, Kubernetes and Prometheus are written in it) and
  has a strong standard library for HTTP servers.
- *No database:* The orbit data is public and can be re-fetched at any
  time, and we need no user accounts or history. Skipping the database
  removes a service we would otherwise have to run, secure and back up.
- *TypeScript, Vite, globe.gl:* The frontend is not the learning goal.
  globe.gl provides the 3D globe out of the box, and TypeScript catches
  errors before runtime. Not using a UI framework keeps the focus on the
  backend and the infrastructure.
- *Docker and nginx with HTTPS:* Containers make the setup reproducible
  and isolate the services from each other. nginx terminates TLS and lets
  us harden the public entry point in one place.