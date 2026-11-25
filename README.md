# Sat-Tracker

Satellite and Space Tracker.

A web app that shows satellites, space stations and more on a 3D globe.
It runs in Docker, so you can deploy it on your own machine or home server.

Status: in development, current version `v0.1.0`

## Stack

- Go
- TypeScript
- Docker
- Nginx
- various public APIs for satellite and space data

## What you need

You need Docker (with Compose and Buildx), `mkcert` for a local HTTPS certificate, and `make`.

### Arch Linux
```bash
sudo pacman -S docker docker-buildx docker-compose mkcert nss make
sudo systemctl enable --now docker
sudo usermod -aG docker $USER
```

### Ubuntu 
```bash
sudo apt update
sudo apt install docker.io docker-compose-v2 docker-buildx mkcert libnss3-tools make
sudo systemctl enable --now docker
sudo usermod -aG docker $USER
```

Log out and back in once, so the `docker` group applies.

## Setup

Get the code:

```bash
git clone https://github.com/csteudin/SaS-Tracker.git
cd SaS-Tracker
```

Create the local HTTPS certificate. This is only for `localhost`, and the key never goes into git:

```bash
mkcert -install
mkdir -p deploy/certs
mkcert -cert-file deploy/certs/localhost.pem \
       -key-file  deploy/certs/localhost-key.pem \
       localhost 127.0.0.1 ::1
chmod 644 deploy/certs/localhost-key.pem
```

Restart your browser once, so it trusts the new certificate.

## Run it

```bash
make up
```

Then open https://localhost:8443

Quick check from the terminal:

```bash
curl https://localhost:8443/api/healthz
```

## Commands

- `make up` builds and starts everything
- `make down` stops everything
- `make logs` shows the logs
- `make re` rebuilds everything from scratch
- `make fclean` removes containers, images and build folders
