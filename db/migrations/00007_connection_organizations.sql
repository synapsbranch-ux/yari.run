-- +goose Up
-- The rewrap job walks every Connection, but row-level security hides rows until the organization
-- is known. This function returns only the organization ids that hold Connections, in the style
-- of 00004_lookup_functions.sql, and only the broker may call it.
GRANT SELECT (organization_id) ON connections TO yari_lookup;
CREATE POLICY lookup_read ON connections FOR SELECT TO yari_lookup USING (true);

-- +goose StatementBegin
CREATE FUNCTION connection_organizations() RETURNS SETOF uuid
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
    SELECT DISTINCT c.organization_id FROM public.connections c
$$;
-- +goose StatementEnd
ALTER FUNCTION connection_organizations() OWNER TO yari_lookup;
REVOKE ALL ON FUNCTION connection_organizations() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION connection_organizations() TO yari_broker;

-- +goose Down
DROP FUNCTION connection_organizations();
DROP POLICY lookup_read ON connections;
REVOKE SELECT (organization_id) ON connections FROM yari_lookup;
