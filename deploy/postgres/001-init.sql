\getenv app_password DB_APP_PASSWORD
\getenv migrator_password DB_MIGRATOR_PASSWORD

CREATE ROLE attendance
    LOGIN PASSWORD :'app_password';

CREATE ROLE attendance_migrator
    LOGIN PASSWORD :'migrator_password';

REVOKE ALL ON DATABASE attendance FROM PUBLIC;

GRANT CONNECT ON DATABASE attendance
    TO attendance, attendance_migrator;

REVOKE CREATE ON SCHEMA public FROM PUBLIC;

GRANT USAGE, CREATE ON SCHEMA public
    TO attendance_migrator;

GRANT USAGE ON SCHEMA public
    TO attendance;
