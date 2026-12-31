-- name: GetEmployeeByKeycloakSub :one
SELECT *
FROM employees
WHERE keycloak_sub = $1;
