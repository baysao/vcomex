-- Down Migration 000006: Broker Order Management

DROP TABLE IF EXISTS order_matches;
DROP TABLE IF EXISTS position_closures;
DROP TABLE IF EXISTS order_modifications;
DROP TABLE IF EXISTS broker_orders;
