BEGIN;

-- Удаляются только данные lab6. Версии продуктов, BOM и ХО/СХД сохраняются.
-- Сначала восстановить функцию 007, чтобы копирование больше не обращалось к tm.
CREATE OR REPLACE FUNCTION lab5_copy_product(p_source INT, p_name TEXT, p_change TEXT, p_modification BOOLEAN)
RETURNS INT LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE
    source product%ROWTYPE;
    new_id INT;
BEGIN
    SELECT * INTO source FROM product WHERE product_id = p_source;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'source product % does not exist', p_source USING ERRCODE = 'P0002';
    END IF;
    IF source.frozen_at IS NULL THEN
        RAISE EXCEPTION 'source product must be frozen before copying' USING ERRCODE = '23514';
    END IF;
    IF NULLIF(btrim(p_name), '') IS NULL OR NULLIF(btrim(p_change), '') IS NULL OR p_modification IS NULL THEN
        RAISE EXCEPTION 'name, change description and copy mode are required' USING ERRCODE = '23514';
    END IF;
    INSERT INTO product(name, short_name, description, category_id, ei_id, base_product_id, previous_version_id, change_description)
    VALUES (btrim(p_name), source.short_name, source.description, source.category_id, source.ei_id,
            CASE WHEN p_modification THEN source.product_id ELSE source.base_product_id END,
            CASE WHEN p_modification THEN NULL ELSE source.product_id END, btrim(p_change))
    RETURNING product_id INTO new_id;

    -- Копируем позиции верхнего уровня, сохраняя ссылки на точные версии компонентов.
    -- is_base не нужен: итоговый состав целиком принадлежит новой записи.
    INSERT INTO product_specification(product_id, component_id, quantity, for_quantity, ei_id)
    SELECT new_id, component_id, quantity, for_quantity, ei_id
    FROM product_specification WHERE product_id = source.product_id ORDER BY specification_id;
    INSERT INTO product__enum_value(product_id, value_id)
    SELECT new_id, value_id FROM product__enum_value WHERE product_id = source.product_id ORDER BY value_id;
    INSERT INTO product_parameter_value(int_value, float_value, string_value, date_value, class_id, value_id, product_id)
    SELECT int_value, float_value, string_value, date_value, class_id, value_id, new_id
    FROM product_parameter_value WHERE product_id = source.product_id ORDER BY parameter_id;
    RETURN new_id;
END;
$$;

DROP TRIGGER product_lab6_guard ON product;
DROP TRIGGER enum_value_lab6_guard ON enum_value;
DROP TRIGGER enum_value_lab6_lock ON enum_value;
DROP FUNCTION tr_to(INT, NUMERIC);
DROP FUNCTION sum_mr(INT, NUMERIC);
DROP FUNCTION mr_q(INT, NUMERIC);
DROP FUNCTION find_tm(INT);
DROP FUNCTION lab6_walk(INT);
DROP FUNCTION lab6_check_quantity(NUMERIC);
DROP FUNCTION lab6_copy_route(INT, INT);
DROP FUNCTION lab6_guard_product();
DROP FUNCTION lab6_validate_route(INT);
DROP FUNCTION lab6_guard_qualification();

DROP TABLE operation_input;
DROP TABLE tm;
DROP TABLE grc;
DROP TABLE grc_categories;
DROP TABLE profession_categories;
DROP TABLE operation_categories;

DROP FUNCTION lab6_check_edges();
DROP FUNCTION lab6_guard_input();
DROP FUNCTION lab6_guard_tm();
DROP FUNCTION lab6_lock_routes();
DROP FUNCTION lab6_qualification_category();

COMMIT;

