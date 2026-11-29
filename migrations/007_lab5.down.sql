BEGIN;

-- Существующие строки product, каталога и ХО/СХД сохраняются.
-- Удаляются составы и метаданные версий, принадлежащие lab5.
DROP FUNCTION calc_bom_by_class(INT, NUMERIC, INT, BOOLEAN);
DROP FUNCTION calc_bom(INT, NUMERIC, INT, BOOLEAN);
DROP FUNCTION find_bom(INT);
DROP FUNCTION register_change(INT, TEXT);
DROP FUNCTION create_modification(INT, VARCHAR);
DROP FUNCTION lab5_copy_product(INT, TEXT, TEXT, BOOLEAN);
DROP FUNCTION freeze_product(INT);

DROP TRIGGER product_parameter_value_lab5_guard ON product_parameter_value;
DROP TRIGGER product_enum_value_lab5_guard ON product__enum_value;
DROP TABLE product_specification;
DROP TRIGGER product_lab5_guard ON product;

DROP FUNCTION lab5_guard_product_values();
DROP FUNCTION lab5_guard_specification();
DROP FUNCTION lab5_touch_draft(INT);
DROP FUNCTION lab5_guard_product();

ALTER TABLE product
    DROP CONSTRAINT product_ei_fk,
    DROP CONSTRAINT product_base_fk,
    DROP CONSTRAINT product_previous_fk,
    DROP CONSTRAINT product_previous_version_uq,
    DROP CONSTRAINT product_base_check,
    DROP CONSTRAINT product_previous_check,
    DROP CONSTRAINT product_frozen_unit_check,
    DROP CONSTRAINT product_change_description_check;
DROP INDEX product_ei_idx;
DROP INDEX product_base_idx;
ALTER TABLE product
    DROP COLUMN ei_id,
    DROP COLUMN base_product_id,
    DROP COLUMN previous_version_id,
    DROP COLUMN created_at,
    DROP COLUMN frozen_at,
    DROP COLUMN change_description;

COMMIT;
