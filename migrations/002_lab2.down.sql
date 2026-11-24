ALTER TABLE product_categories
DROP COLUMN IF EXISTS sort_order;

DROP TABLE IF EXISTS product__enum_value;
DROP TABLE IF EXISTS enum_value;
DROP TABLE IF EXISTS enum_categories;
