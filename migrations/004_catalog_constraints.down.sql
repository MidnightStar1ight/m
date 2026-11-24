DROP INDEX IF EXISTS product_categories_name_parent_uq;
DROP INDEX IF EXISTS product_categories_short_name_parent_uq;

ALTER TABLE product__enum_value
    DROP CONSTRAINT IF EXISTS product__enum_value_product_id_fkey,
    DROP CONSTRAINT IF EXISTS product__enum_value_value_id_fkey;

ALTER TABLE product__enum_value
    ADD CONSTRAINT product__enum_value_product_id_fkey
        FOREIGN KEY (product_id) REFERENCES product(product_id)
        ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE,
    ADD CONSTRAINT product__enum_value_value_id_fkey
        FOREIGN KEY (value_id) REFERENCES enum_value(value_id)
        ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE product_parameter_value
    DROP CONSTRAINT IF EXISTS product_parameter_value_class_id_fkey,
    DROP CONSTRAINT IF EXISTS product_parameter_value_value_id_fkey,
    DROP CONSTRAINT IF EXISTS product_parameter_value_product_id_fkey;

ALTER TABLE product_parameter_value
    ADD CONSTRAINT product_parameter_value_class_id_fkey
        FOREIGN KEY (class_id) REFERENCES class_parameter(class_id)
        ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE,
    ADD CONSTRAINT product_parameter_value_value_id_fkey
        FOREIGN KEY (value_id) REFERENCES enum_value(value_id)
        ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE,
    ADD CONSTRAINT product_parameter_value_product_id_fkey
        FOREIGN KEY (product_id) REFERENCES product(product_id)
        ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;
