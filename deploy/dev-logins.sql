-- Development logins. Run this after signalbox-migrate, which creates the roles.
-- NOINHERIT means that a login has no rights until the service switches its role.
CREATE ROLE signalbox_api LOGIN PASSWORD 'dev' NOINHERIT;
GRANT platform_api TO signalbox_api;
CREATE ROLE signalbox_system LOGIN PASSWORD 'dev' NOINHERIT;
GRANT platform_system TO signalbox_system;
