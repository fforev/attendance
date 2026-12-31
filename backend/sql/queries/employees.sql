-- name: GetEmployeeByKeycloakSub :one
SELECT *
FROM employees
WHERE keycloak_sub = $1;

-- name: GetEmployeeByID :one
SELECT *
FROM employees
WHERE id = $1;
