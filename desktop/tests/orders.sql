\if :seed
CREATE SCHEMA shop;
CREATE TABLE shop.customers (id serial PRIMARY KEY, name text NOT NULL);
CREATE TABLE shop.orders (id serial PRIMARY KEY, customer integer REFERENCES shop.customers, amount numeric(8,2) NOT NULL);
CREATE INDEX totals ON shop.orders (customer, amount DESC);
CREATE FUNCTION shop.tax(numeric) RETURNS numeric LANGUAGE sql IMMUTABLE AS 'SELECT $1 * 0.2';
CREATE VIEW shop.invoice AS SELECT orders.id, name, shop.tax(amount) AS tax FROM shop.orders JOIN shop.customers ON customer = customers.id;
INSERT INTO shop.customers (name) VALUES ('Ada'), ('Zoë');
INSERT INTO shop.orders (customer, amount) VALUES (2, 1.25), (1, 0), (1, 41.99);
ALTER SEQUENCE shop.orders_id_seq RESTART WITH 42;
\endif

SELECT table_name, ordinal_position, column_name, data_type, numeric_precision, numeric_scale, is_nullable, column_default
FROM information_schema.columns WHERE table_schema = 'shop' ORDER BY table_name, ordinal_position;
SELECT conname, pg_get_constraintdef(oid) FROM pg_constraint WHERE connamespace = 'shop'::regnamespace ORDER BY conname;
SELECT * FROM shop.customers ORDER BY id;
SELECT * FROM shop.orders ORDER BY id;
SELECT pg_get_viewdef('shop.invoice'::regclass), pg_get_functiondef('shop.tax(numeric)'::regprocedure);
SELECT * FROM shop.invoice ORDER BY id;
SELECT shop.tax(5);
SELECT indexdef FROM pg_indexes WHERE schemaname = 'shop' ORDER BY indexname;
SELECT last_value, is_called FROM shop.customers_id_seq;
SELECT last_value, is_called FROM shop.orders_id_seq;
