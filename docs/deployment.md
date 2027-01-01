# Deployment

For a running VPS, skip to [backend updates](#backend-updates). Use the full commit
SHA from a successful [CI publish](../.github/workflows/ci.yml) on `main`.

## First deployment

Point `attendance.tixloom.xyz` and `auth.tixloom.xyz` at the VPS. Allow TCP 80,
443 and SSH. Install Docker with Compose, create `/opt/attendance` for the deploy
user and configure the local SSH alias `vps`.

From the repository root, copy the deployment files for the selected release.

```sh
scp -r deploy/compose.prod.yml deploy/Caddyfile deploy/postgres deploy/keycloak vps:/opt/attendance/
ssh vps
```

### VPS shell

Run this in each new VPS shell. Run commands one at a time and stop on any failure.

```sh
cd /opt/attendance
compose() { sudo docker compose -f compose.prod.yml "$@"; }
```

For a new installation only, replace `FULL_COMMIT_SHA` and generate the
[production settings](../deploy/.env.example) once. Keep the file private.

```sh
(
  set -eC
  umask 077
  {
    echo IMAGE_TAG=FULL_COMMIT_SHA
    echo APP_DOMAIN=attendance.tixloom.xyz
    echo AUTH_DOMAIN=auth.tixloom.xyz
    for key in DB_ADMIN_PASSWORD DB_APP_PASSWORD DB_MIGRATOR_PASSWORD KEYCLOAK_DB_PASSWORD OIDC_CLIENT_SECRET
    do
      secret=$(openssl rand -hex 32)
      printf '%s=%s\n' "$key" "$secret"
    done
  } > .env
)
```

### PostgreSQL and migrations

```sh
compose --profile tools config --quiet
compose pull postgres keycloak caddy backend
compose up -d --wait postgres
compose run --rm migrate status
compose run --rm migrate up
compose run --rm migrate status
```

PostgreSQL runs [001-init.sql](../deploy/postgres/001-init.sql) and
[002-keycloak.sql](../deploy/postgres/002-keycloak.sql) only on an empty volume.
For an M2 volume only, preserve the original credentials, add the missing settings,
and run the following once after starting PostgreSQL with the updated Compose file.

```sh
compose exec -T postgres psql -v ON_ERROR_STOP=1 -U postgres -d attendance < postgres/002-keycloak.sql
```

### Keycloak bootstrap

On a fresh Keycloak database, create a [temporary admin](https://www.keycloak.org/server/bootstrap-admin-recovery)
while Keycloak is stopped. Enter a unique password at the prompt. Skip this
step if you already have a permanent admin.

```sh
compose run --rm --no-deps keycloak bootstrap-admin user --username temp-admin
```

Start Keycloak and open a shell in its container.

```sh
compose up -d --wait keycloak
compose exec keycloak bash
```

[Realm import](https://www.keycloak.org/server/importExport) skips an existing
realm. Changing `.env` alone does not rotate database passwords or the OIDC
client secret. Keep the Keycloak client and backend settings in sync.

In the container, define these helpers. Use `use_admin` to enter the current
admin password when switching accounts. For a new account, use a unique password from a password
manager. The helper accepts alphanumeric passwords of at least 32 characters.

```bash
use_admin() {
  admin_user=$1
  read -rsp "Password for $admin_user: " KC_CLI_PASSWORD
  echo
  export KC_CLI_PASSWORD
}
kcadm() {
  /opt/keycloak/bin/kcadm.sh "$@" --no-config --server http://localhost:8080 \
    --realm master --user "$admin_user"
}
create_user() (
  read -rsp "New password for $2: " password
  echo
  [[ "$password" =~ ^[a-zA-Z0-9]{32,}$ ]] || return 1
  printf '{"credentials":[{"type":"password","value":"%s","temporary":false}]}' "$password" |
    kcadm create users -r "$1" -f - -s "username=$2" -s enabled=true "${@:3}"
)
```

Use a permanent username of your choice in place of `operator`. Verify access
with that account before removing the temporary one.

```bash
use_admin temp-admin
create_user master operator -s firstName=Attendance -s lastName=Operator
kcadm add-roles -r master --uusername operator --rolename admin
use_admin operator
kcadm get realms --fields realm
operator_id=$(kcadm get users -r master -q username=operator -q exact=true --fields id --format csv --noquotes)
kcadm get "users/$operator_id/role-mappings/realm" -r master --fields name
```

Confirm both realms and the `admin` role. Only then remove `temp-admin`.

```bash
temp_id=$(kcadm get users -r master -q username=temp-admin -q exact=true --fields id --format csv --noquotes)
[[ "$temp_id" =~ ^[0-9a-f-]{36}$ ]] && kcadm delete "users/$temp_id" -r master
kcadm get users -r master --fields username,enabled
```

### First staff account

Until M5, provision the identity and profile separately. In the same container
shell, create a test user with a unique production password and copy its ID.

```bash
create_user attendance staff -s firstName=Test -s lastName=Staff -s email=staff@example.com -s emailVerified=true
kcadm get users -r attendance -q username=staff -q exact=true --fields id,username
exit
```

Back on the VPS, replace `KEYCLOAK_USER_ID` with the ID from the attendance realm.

```sh
compose exec -T postgres psql -v ON_ERROR_STOP=1 -U postgres -d attendance <<'SQL'
INSERT INTO employees (keycloak_sub, username, email, full_name, role)
VALUES ('KEYCLOAK_USER_ID', 'staff', 'staff@example.com', 'Test Staff', 'staff')
RETURNING id, username, role, is_active;
SQL
```

### HTTPS and API

Start Caddy first. Allow time for certificate issuance. Verify that discovery
returns the issuer `https://auth.tixloom.xyz/realms/attendance` before starting Go.

```sh
compose up -d --wait caddy
curl -fsS https://auth.tixloom.xyz/realms/attendance/.well-known/openid-configuration |
  python3 -c 'import json, sys; print(json.load(sys.stdin)["issuer"])'
compose up -d --wait backend
```

## Verify

From outside the VPS, expect 308, 200, 200, 401, 404 and 404 in order.
The [Caddyfile](../deploy/Caddyfile) keeps admin and master routes private.

```sh
curl -i http://attendance.tixloom.xyz/health
curl -i https://attendance.tixloom.xyz/health
curl -i https://attendance.tixloom.xyz/ready
curl -i https://attendance.tixloom.xyz/api/v1/me
curl -I https://auth.tixloom.xyz/admin/
curl -I https://auth.tixloom.xyz/realms/master/
```

Sign in via [login](https://attendance.tixloom.xyz/auth/login). Until M6, the
redirect to `/` ends in 404. Check the employee ID and role at
[the profile endpoint](https://attendance.tixloom.xyz/api/v1/me).
To sign out, open [health](https://attendance.tixloom.xyz/health) and run
this in the browser console.

```js
const form = document.createElement("form");
form.method = "POST";
form.action = "/auth/logout";
document.body.appendChild(form);
form.submit();
```

The profile should now return 401 and login should prompt for credentials again.
If a check fails, inspect `compose ps` and `compose logs --tail=50 backend keycloak caddy`
on the VPS. Redact sensitive data before sharing logs.

## Backend updates

Use the [VPS shell](#vps-shell) helper. Record the running image, save the
current configuration and take a database dump before migrations.

```sh
compose images backend
backup=$(mktemp -d /opt/attendance/backup.XXXXXXXX)
cp .env compose.prod.yml Caddyfile "$backup/"
compose exec -T postgres pg_dump -U postgres -d attendance -Fc > "$backup/attendance.dump"
compose exec -T postgres pg_restore --list < "$backup/attendance.dump"
```

This local backup covers the app database and top-level configuration. Before a Keycloak upgrade, also dump the
`keycloak` database and preserve the realm configuration. Keep off-host copies.

Set `IMAGE_TAG` in `.env` to the published SHA. Review pending migrations for
compatibility with the running backend before applying them.

```sh
compose --profile tools config --quiet
compose pull backend
compose run --rm migrate status
compose run --rm migrate up
compose up -d --no-deps --wait backend
```

[Verify](#verify) after every update. For changes to the Caddy configuration,
copy the updated files and run `compose up -d --force-recreate caddy`.

## Rollback

If the previous backend supports the current schema, restore its `IMAGE_TAG`
and any changed configuration, then run the following and [verify](#verify).

```sh
compose config --quiet
compose pull backend
compose up -d --no-deps --wait backend
```

Image rollback leaves migrations in place. For incompatible changes, pause
writes and review a forward fix or a tested restore plan before proceeding.
Avoid automatic `migrate down` and `docker compose down -v`. They can destroy data.
