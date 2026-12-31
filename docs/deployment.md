# Deployment

The VPS runs [Docker Compose](../deploy/compose.prod.yml) in `/opt/attendance`.
[CI](../.github/workflows/ci.yml) tags each published backend image with the full
commit SHA. Use a successful push to `main` for each deployment.

## First deployment

Point `attendance.tixloom.xyz` at the VPS. Allow inbound TCP on ports 80 and 443
and keep SSH accessible. Install Docker with Compose and create `/opt/attendance`
with write access for the deployment user.

From the repository root, copy the deployment files using your SSH alias for the VPS.

```sh
scp -r deploy/compose.prod.yml deploy/Caddyfile deploy/postgres vps:/opt/attendance/
ssh vps
```

On the VPS, replace `FULL_COMMIT_SHA` and generate credentials once.
PostgreSQL runs [the initialization script](../deploy/postgres/001-init.sql)
only on an empty data volume. Editing passwords in `.env` later will not rotate them.

```sh
cd /opt/attendance
(
  set -eC
  umask 077
  admin=$(openssl rand -hex 32)
  app=$(openssl rand -hex 32)
  migrator=$(openssl rand -hex 32)
  cat > .env <<ENV
IMAGE_TAG=FULL_COMMIT_SHA
APP_DOMAIN=attendance.tixloom.xyz
DB_ADMIN_PASSWORD=$admin
DB_APP_PASSWORD=$app
DB_MIGRATOR_PASSWORD=$migrator
ENV
)
```

Validate without printing secrets, then start the stack.

```sh
sudo docker compose -f compose.prod.yml config --quiet &&
sudo docker compose -f compose.prod.yml pull &&
sudo docker compose -f compose.prod.yml up -d --wait
```

## Verify

Run these checks from outside the VPS after every deployment or rollback.
Allow time for Caddy to obtain its first certificate.

```sh
curl -i http://attendance.tixloom.xyz/health
curl -i https://attendance.tixloom.xyz/health
curl -i https://attendance.tixloom.xyz/ready
```

Expect a 308 redirect to HTTPS and two 200 responses with empty bodies.
If a check fails, inspect the services on the VPS.

```sh
cd /opt/attendance
sudo docker compose -f compose.prod.yml ps
sudo docker compose -f compose.prod.yml logs --tail=50
```

## Update or roll back the backend

For image-only changes, record the running image before editing `IMAGE_TAG`
in `.env`. Use the new SHA to update or the previous working SHA to roll back.
Check that the target image supports the current database schema. An image
rollback leaves database changes in place.

```sh
cd /opt/attendance
sudo docker compose -f compose.prod.yml images backend
nano .env
sudo docker compose -f compose.prod.yml pull backend &&
sudo docker compose -f compose.prod.yml up -d --no-deps --wait backend
```

[Verify the deployment](#verify). If the update fails, restore the previous
tag and repeat the backend commands. Avoid `docker compose down -v`, which
deletes the database and Caddy volumes.
