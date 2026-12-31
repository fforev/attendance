\getenv keycloak_sub KEYCLOAK_SUB

INSERT INTO employees (
    keycloak_sub,
    username,
    email,
    full_name,
    role
)
VALUES (
    :'keycloak_sub',
    'staff',
    'staff@example.com',
    'Test Staff',
    'staff'
)
ON CONFLICT (keycloak_sub) DO NOTHING;
