BEGIN;

ALTER TABLE enum_categories DROP CONSTRAINT enum_categories_parent_id_fkey;
ALTER TABLE enum_categories ADD CONSTRAINT enum_categories_parent_id_fkey
    FOREIGN KEY (parent_id) REFERENCES enum_categories(category_id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE enum_value DROP CONSTRAINT enum_value_category_id_fkey;
ALTER TABLE enum_value ADD CONSTRAINT enum_value_category_id_fkey
    FOREIGN KEY (category_id) REFERENCES enum_categories(category_id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE class_parameter DROP CONSTRAINT class_parameter_enum_category_id_fkey;
ALTER TABLE class_parameter ADD CONSTRAINT class_parameter_enum_category_id_fkey
    FOREIGN KEY (enum_category_id) REFERENCES enum_categories(category_id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE product__enum_value DROP CONSTRAINT product__enum_value_value_id_fkey;
ALTER TABLE product__enum_value ADD CONSTRAINT product__enum_value_value_id_fkey
    FOREIGN KEY (value_id) REFERENCES enum_value(value_id) ON DELETE CASCADE;

ALTER TABLE product_parameter_value DROP CONSTRAINT product_parameter_value_value_id_fkey;
ALTER TABLE product_parameter_value ADD CONSTRAINT product_parameter_value_value_id_fkey
    FOREIGN KEY (value_id) REFERENCES enum_value(value_id) ON DELETE CASCADE;
ALTER TABLE enum_categories DROP CONSTRAINT enum_categories_type_check;
DROP INDEX enum_categories_parent_idx;
DROP INDEX enum_value_category_sort_idx;

COMMIT;
