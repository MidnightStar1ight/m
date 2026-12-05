BEGIN;

-- lab6: только новые таблицы и расширение жизненного цикла lab5.
CREATE TABLE operation_categories (
    category_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    short_name VARCHAR(20),
    parent_id INT REFERENCES operation_categories(category_id) ON DELETE RESTRICT,
    CONSTRAINT operation_categories_parent_check CHECK (parent_id <> category_id),
    CONSTRAINT operation_categories_name_check CHECK (NULLIF(btrim(name), '') IS NOT NULL)
);
CREATE INDEX operation_categories_parent_idx ON operation_categories(parent_id);
CREATE TRIGGER operation_categories_lock_tree
BEFORE INSERT OR UPDATE OF category_id, parent_id ON operation_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_lock_category_tree();
CREATE TRIGGER operation_categories_check_tree
AFTER INSERT OR UPDATE OF category_id, parent_id ON operation_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_check_category_tree();

CREATE TABLE profession_categories (
    category_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    short_name VARCHAR(20),
    parent_id INT REFERENCES profession_categories(category_id) ON DELETE RESTRICT,
    CONSTRAINT profession_categories_parent_check CHECK (parent_id <> category_id),
    CONSTRAINT profession_categories_name_check CHECK (NULLIF(btrim(name), '') IS NOT NULL)
);
CREATE INDEX profession_categories_parent_idx ON profession_categories(parent_id);
CREATE TRIGGER profession_categories_lock_tree
BEFORE INSERT OR UPDATE OF category_id, parent_id ON profession_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_lock_category_tree();
CREATE TRIGGER profession_categories_check_tree
AFTER INSERT OR UPDATE OF category_id, parent_id ON profession_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_check_category_tree();

CREATE TABLE grc_categories (
    category_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    short_name VARCHAR(20),
    parent_id INT REFERENCES grc_categories(category_id) ON DELETE RESTRICT,
    CONSTRAINT grc_categories_parent_check CHECK (parent_id <> category_id),
    CONSTRAINT grc_categories_name_check CHECK (NULLIF(btrim(name), '') IS NOT NULL)
);
CREATE INDEX grc_categories_parent_idx ON grc_categories(parent_id);
CREATE TRIGGER grc_categories_lock_tree
BEFORE INSERT OR UPDATE OF category_id, parent_id ON grc_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_lock_category_tree();
CREATE TRIGGER grc_categories_check_tree
AFTER INSERT OR UPDATE OF category_id, parent_id ON grc_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_check_category_tree();

CREATE TABLE grc (
    grc_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id INT NOT NULL REFERENCES grc_categories(category_id) ON DELETE RESTRICT,
    shd_id INT NOT NULL REFERENCES shd(shd_id) ON DELETE RESTRICT
);
CREATE INDEX grc_category_idx ON grc(category_id);
CREATE INDEX grc_shd_idx ON grc(shd_id);

CREATE TABLE tm (
    tm_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id INT NOT NULL REFERENCES product(product_id) ON DELETE CASCADE,
    num INT NOT NULL,
    operation_category_id INT NOT NULL REFERENCES operation_categories(category_id) ON DELETE RESTRICT,
    profession_category_id INT REFERENCES profession_categories(category_id) ON DELETE RESTRICT,
    grc_id INT REFERENCES grc(grc_id) ON DELETE RESTRICT,
    qualification_id INT REFERENCES enum_value(value_id) ON DELETE RESTRICT,
    is_purchase BOOLEAN NOT NULL DEFAULT FALSE,
    setup_time NUMERIC(20,6) NOT NULL DEFAULT 0,
    run_time NUMERIC(20,6) NOT NULL DEFAULT 0,
    CONSTRAINT tm_product_num_uq UNIQUE(product_id, num),
    CONSTRAINT tm_num_check CHECK (num > 0),
    CONSTRAINT tm_setup_check CHECK (setup_time >= 0 AND setup_time < 'Infinity'::NUMERIC),
    CONSTRAINT tm_run_check CHECK (run_time >= 0 AND run_time < 'Infinity'::NUMERIC),
    CONSTRAINT tm_resources_check CHECK (
        (is_purchase AND grc_id IS NULL AND profession_category_id IS NULL
            AND qualification_id IS NULL AND setup_time = 0 AND run_time = 0)
        OR (NOT is_purchase AND grc_id IS NOT NULL AND profession_category_id IS NOT NULL
            AND qualification_id IS NOT NULL)
    )
);
CREATE INDEX tm_operation_category_idx ON tm(operation_category_id);
CREATE INDEX tm_profession_category_idx ON tm(profession_category_id);
CREATE INDEX tm_grc_idx ON tm(grc_id);
CREATE INDEX tm_qualification_idx ON tm(qualification_id);

CREATE TABLE operation_input (
    output_tm_id INT NOT NULL REFERENCES tm(tm_id) ON DELETE CASCADE,
    input_tm_id INT NOT NULL REFERENCES tm(tm_id) ON DELETE RESTRICT,
    quantity NUMERIC(20,6) NOT NULL,
    for_quantity NUMERIC(20,6) NOT NULL DEFAULT 1,
    PRIMARY KEY (output_tm_id, input_tm_id),
    CONSTRAINT operation_input_self_check CHECK (output_tm_id <> input_tm_id),
    CONSTRAINT operation_input_quantity_check CHECK (quantity > 0 AND quantity < 'Infinity'::NUMERIC),
    CONSTRAINT operation_input_for_quantity_check CHECK (for_quantity > 0 AND for_quantity < 'Infinity'::NUMERIC)
);
CREATE INDEX operation_input_source_idx ON operation_input(input_tm_id);

-- Категория квалификаций задаётся конфигурацией соединений, не названием справочника:
-- SET lab6.qualification_category_id = '123';
-- Для постоянной настройки: ALTER DATABASE <db> SET lab6.qualification_category_id = '123';
-- После ALTER DATABASE нужны новые соединения. Фикстуры/настройка значения — отдельный этап.
-- Не заданная настройка допускает старые продукты и закупные маршруты, но не производство.
CREATE FUNCTION lab6_qualification_category() RETURNS INT
LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
DECLARE
    configured TEXT := current_setting('lab6.qualification_category_id', TRUE);
    result INT;
BEGIN
    IF configured IS NULL OR configured !~ '^[1-9][0-9]*$' THEN
        RAISE EXCEPTION 'configure lab6.qualification_category_id before creating manufacturing routes'
            USING ERRCODE = '23514';
    END IF;
    BEGIN
        result := configured::INT;
    EXCEPTION WHEN numeric_value_out_of_range THEN
        RAISE EXCEPTION 'invalid lab6.qualification_category_id' USING ERRCODE = '23514';
    END;
    IF NOT EXISTS (SELECT 1 FROM enum_categories WHERE category_id = result) THEN
        RAISE EXCEPTION 'qualification category does not exist' USING ERRCODE = '23503';
    END IF;
    RETURN result;
END;
$$;

-- Небольшой учебный граф: изменения маршрута сериализуются с изменениями product.
-- Блокировка берётся ДО строк tm, чтобы порядок был product -> tm -> enum_value.
-- lab5_touch_draft дополнительно создаёт MVCC-версию: старый REPEATABLE READ не
-- может редактировать граф по устаревшему снимку после чужой фиксации.
CREATE FUNCTION lab6_lock_routes() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
    LOCK TABLE product IN SHARE ROW EXCLUSIVE MODE;
    RETURN NULL;
END;
$$;
CREATE TRIGGER tm_lock_routes BEFORE INSERT OR UPDATE OR DELETE ON tm
FOR EACH STATEMENT EXECUTE FUNCTION lab6_lock_routes();
CREATE TRIGGER operation_input_lock_routes BEFORE INSERT OR UPDATE OR DELETE ON operation_input
FOR EACH STATEMENT EXECUTE FUNCTION lab6_lock_routes();

CREATE FUNCTION lab6_guard_tm() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE
    owner_id INT;
    category INT;
BEGIN
    IF TG_OP = 'UPDATE' AND (NEW.tm_id IS DISTINCT FROM OLD.tm_id OR NEW.product_id IS DISTINCT FROM OLD.product_id) THEN
        RAISE EXCEPTION 'route identity and owner cannot be changed' USING ERRCODE = '23514';
    END IF;
    owner_id := CASE WHEN TG_OP = 'DELETE' THEN OLD.product_id ELSE NEW.product_id END;
    IF TG_OP = 'DELETE' AND NOT EXISTS (SELECT 1 FROM product WHERE product_id = owner_id) THEN
        -- Каскад product -> tm: родитель уже удалён. До первой позиции удалить
        -- все внутренние рёбра маршрута, иначе входной FK RESTRICT остановит каскад.
        DELETE FROM operation_input WHERE output_tm_id IN (SELECT tm_id FROM tm WHERE product_id = owner_id);
        RETURN OLD;
    END IF;
    PERFORM lab5_touch_draft(owner_id);
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    IF NOT EXISTS (SELECT 1 FROM product WHERE product_id = owner_id AND ei_id IS NOT NULL) THEN
        RAISE EXCEPTION 'route product needs a unit' USING ERRCODE = '23514';
    END IF;
    IF NOT NEW.is_purchase THEN
        category := lab6_qualification_category();
        -- MVCC-запись защищает от конкурентного переноса значения в другое перечисление.
        UPDATE enum_value SET name = name WHERE value_id = NEW.qualification_id;
        IF NOT FOUND THEN
            RAISE EXCEPTION 'qualification does not exist' USING ERRCODE = '23503';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM enum_value WHERE value_id = NEW.qualification_id AND category_id = category) THEN
            RAISE EXCEPTION 'value does not belong to qualification enumeration' USING ERRCODE = '23514';
        END IF;
        IF EXISTS (SELECT 1 FROM tm t JOIN enum_value v ON v.value_id = t.qualification_id
                   WHERE v.category_id IS DISTINCT FROM category) THEN
            RAISE EXCEPTION 'qualification configuration differs from existing routes' USING ERRCODE = '23514';
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER tm_guard BEFORE INSERT OR UPDATE OR DELETE ON tm
FOR EACH ROW EXECUTE FUNCTION lab6_guard_tm();

CREATE FUNCTION lab6_guard_input() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE
    output_id INT;
    owner_id INT;
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.output_tm_id IS DISTINCT FROM OLD.output_tm_id THEN
        RAISE EXCEPTION 'input owner cannot be changed' USING ERRCODE = '23514';
    END IF;
    output_id := CASE WHEN TG_OP = 'DELETE' THEN OLD.output_tm_id ELSE NEW.output_tm_id END;
    SELECT product_id INTO owner_id FROM tm WHERE tm_id = output_id;
    IF NOT FOUND THEN
        IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
        RAISE EXCEPTION 'output operation does not exist' USING ERRCODE = '23503';
    END IF;
    IF EXISTS (SELECT 1 FROM product WHERE product_id = owner_id) THEN
        PERFORM lab5_touch_draft(owner_id);
    END IF;
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER operation_input_guard BEFORE INSERT OR UPDATE OR DELETE ON operation_input
FOR EACH ROW EXECUTE FUNCTION lab6_guard_input();

-- Проверка итогового состояния оператора нужна также при смене num/is_purchase в tm.
CREATE FUNCTION lab6_check_edges() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM operation_input e
        JOIN tm o ON o.tm_id = e.output_tm_id
        JOIN tm i ON i.tm_id = e.input_tm_id
        JOIN product p ON p.product_id = i.product_id
        WHERE o.is_purchase
           OR (o.product_id = i.product_id AND i.num >= o.num)
           OR (o.product_id <> i.product_id AND
               (p.frozen_at IS NULL OR i.num <> (SELECT max(t.num) FROM tm t WHERE t.product_id = i.product_id)))
    ) THEN
        RAISE EXCEPTION 'invalid route input: purchase, order or unfrozen/nonfinal external source'
            USING ERRCODE = '23514';
    END IF;
    RETURN NULL;
END;
$$;
CREATE TRIGGER tm_check_edges AFTER INSERT OR UPDATE OR DELETE ON tm
FOR EACH STATEMENT EXECUTE FUNCTION lab6_check_edges();
CREATE TRIGGER operation_input_check_edges AFTER INSERT OR UPDATE OR DELETE ON operation_input
FOR EACH STATEMENT EXECUTE FUNCTION lab6_check_edges();

CREATE FUNCTION lab6_guard_qualification() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
    IF NEW.category_id IS DISTINCT FROM OLD.category_id AND
       EXISTS (SELECT 1 FROM tm WHERE qualification_id = OLD.value_id) THEN
        RAISE EXCEPTION 'used qualification cannot change enumeration' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER enum_value_lab6_lock BEFORE UPDATE OF category_id ON enum_value
FOR EACH STATEMENT EXECUTE FUNCTION lab6_lock_routes();
CREATE TRIGGER enum_value_lab6_guard BEFORE UPDATE OF category_id ON enum_value
FOR EACH ROW EXECUTE FUNCTION lab6_guard_qualification();

-- Без обращения к настройке квалификаций: уже записанные маршруты должны читаться
-- также соединениями без настройки. Принадлежность проверена при записи и защищена.
CREATE FUNCTION lab6_validate_route(p_product_id INT) RETURNS INT
LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
DECLARE
    final_id INT;
    reached INT[];
BEGIN
    IF NOT EXISTS (SELECT 1 FROM product WHERE product_id = p_product_id) THEN
        RAISE EXCEPTION 'product % does not exist', p_product_id USING ERRCODE = 'P0002';
    END IF;
    SELECT tm_id INTO final_id FROM tm WHERE product_id = p_product_id ORDER BY num DESC LIMIT 1;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'product % has no route', p_product_id USING ERRCODE = '23514';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM product WHERE product_id = p_product_id AND ei_id IS NOT NULL) THEN
        RAISE EXCEPTION 'route product needs a unit' USING ERRCODE = '23514';
    END IF;
    WITH RECURSIVE nodes(id) AS (
        SELECT final_id
        UNION
        SELECT e.input_tm_id FROM nodes n JOIN operation_input e ON e.output_tm_id = n.id
    ) SELECT array_agg(id) INTO reached FROM nodes;
    IF EXISTS (SELECT 1 FROM tm WHERE product_id = p_product_id AND NOT tm_id = ANY(reached)) THEN
        RAISE EXCEPTION 'route contains operations disconnected from its final result' USING ERRCODE = '23514';
    END IF;
    -- Для производственной позиции без входов ещё не описана технология.
    IF EXISTS (SELECT 1 FROM tm t WHERE t.tm_id = ANY(reached) AND NOT t.is_purchase
               AND NOT EXISTS (SELECT 1 FROM operation_input e WHERE e.output_tm_id = t.tm_id)) THEN
        RAISE EXCEPTION 'manufacturing operation needs input resources' USING ERRCODE = '23514';
    END IF;
    RETURN final_id;
END;
$$;

CREATE FUNCTION lab6_guard_product() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM tm WHERE product_id = NEW.product_id) THEN
        IF NEW.ei_id IS NULL THEN
            RAISE EXCEPTION 'route product needs a unit' USING ERRCODE = '23514';
        END IF;
        IF OLD.frozen_at IS NULL AND NEW.frozen_at IS NOT NULL THEN
            PERFORM lab6_validate_route(NEW.product_id);
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER product_lab6_guard BEFORE UPDATE OF ei_id, frozen_at ON product
FOR EACH ROW EXECUTE FUNCTION lab6_guard_product();

-- Копирование в два прохода. num однозначно связывает старую и новую позицию.
CREATE FUNCTION lab6_copy_route(p_source INT, p_target INT) RETURNS VOID
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM product WHERE product_id = p_source AND frozen_at IS NOT NULL) THEN
        RAISE EXCEPTION 'route source must be frozen' USING ERRCODE = '23514';
    END IF;
    PERFORM lab5_touch_draft(p_target);
    INSERT INTO tm(product_id,num,operation_category_id,profession_category_id,grc_id,qualification_id,is_purchase,setup_time,run_time)
    SELECT p_target,num,operation_category_id,profession_category_id,grc_id,qualification_id,is_purchase,setup_time,run_time
    FROM tm WHERE product_id = p_source ORDER BY num;
    INSERT INTO operation_input(output_tm_id,input_tm_id,quantity,for_quantity)
    SELECT dst.tm_id, CASE WHEN inp.product_id = p_source THEN mapped.tm_id ELSE inp.tm_id END,
           e.quantity,e.for_quantity
    FROM tm src JOIN operation_input e ON e.output_tm_id = src.tm_id
    JOIN tm inp ON inp.tm_id = e.input_tm_id
    JOIN tm dst ON dst.product_id = p_target AND dst.num = src.num
    LEFT JOIN tm mapped ON mapped.product_id = p_target AND mapped.num = inp.num
    WHERE src.product_id = p_source;
END;
$$;

-- Один путь обхода = отдельное вхождение ресурса; повторные вхождения не теряются.
CREATE FUNCTION lab6_walk(p_tm_id INT)
RETURNS TABLE(tm_id INT, depth INT, tm_path INT[], normalized_quantity NUMERIC)
LANGUAGE sql STABLE SET search_path FROM CURRENT AS $$
    WITH RECURSIVE route AS (
        SELECT t.tm_id, 0 AS depth, ARRAY[t.tm_id] AS path, 1::NUMERIC AS amount
        FROM tm t WHERE t.tm_id = p_tm_id
        UNION ALL
        SELECT i.tm_id, r.depth+1, r.path || i.tm_id, r.amount * e.quantity/e.for_quantity
        FROM route r JOIN operation_input e ON e.output_tm_id = r.tm_id
        JOIN tm i ON i.tm_id = e.input_tm_id
        WHERE NOT i.tm_id = ANY(r.path)
    )
    SELECT r.tm_id,r.depth,r.path,r.amount FROM route r;
$$;

CREATE FUNCTION find_tm(p_id_el INT)
RETURNS TABLE(tm_id INT, product_id INT, num INT, operation_category_id INT,
              profession_category_id INT, grc_id INT, qualification_id INT,
              is_purchase BOOLEAN, setup_time NUMERIC, run_time NUMERIC,
              depth INT, tm_path INT[], normalized_quantity NUMERIC)
LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
DECLARE final_id INT;
BEGIN
    final_id := lab6_validate_route(p_id_el);
    RETURN QUERY SELECT t.tm_id,t.product_id,t.num,t.operation_category_id,t.profession_category_id,
        t.grc_id,t.qualification_id,t.is_purchase,t.setup_time,t.run_time,w.depth,w.tm_path,w.normalized_quantity
    FROM lab6_walk(final_id) w JOIN tm t ON t.tm_id = w.tm_id ORDER BY w.tm_path;
END;
$$;

CREATE FUNCTION lab6_check_quantity(p_q NUMERIC) RETURNS VOID
LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
    IF p_q IS NULL OR NOT (p_q > 0 AND p_q < 'Infinity'::NUMERIC) THEN
        RAISE EXCEPTION 'requested quantity must be finite and positive' USING ERRCODE = '23514';
    END IF;
END;
$$;

-- MR_Q: только закупные листья; закупной корень возвращает сам себя.
-- ЕИ берётся из версии продукта, повторения по разным путям суммируются.
CREATE FUNCTION mr_q(p_id_to INT, p_q NUMERIC)
RETURNS TABLE(product_id INT, ei_id INT, total_quantity NUMERIC)
LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
DECLARE owner_id INT;
BEGIN
    PERFORM lab6_check_quantity(p_q);
    SELECT t.product_id INTO owner_id FROM tm t WHERE t.tm_id = p_id_to;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'operation % does not exist', p_id_to USING ERRCODE = 'P0002';
    END IF;
    PERFORM lab6_validate_route(owner_id);
    RETURN QUERY SELECT t.product_id,p.ei_id,sum(w.normalized_quantity*p_q)
    FROM lab6_walk(p_id_to) w JOIN tm t ON t.tm_id=w.tm_id JOIN product p ON p.product_id=t.product_id
    WHERE t.is_purchase GROUP BY t.product_id,p.ei_id ORDER BY t.product_id,p.ei_id;
END;
$$;

CREATE FUNCTION sum_mr(p_id_el INT, p_q NUMERIC)
RETURNS TABLE(product_id INT, ei_id INT, total_quantity NUMERIC)
LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
DECLARE final_id INT;
BEGIN
    PERFORM lab6_check_quantity(p_q);
    final_id := lab6_validate_route(p_id_el);
    RETURN QUERY SELECT * FROM mr_q(final_id,p_q);
END;
$$;

-- Один запрос — одна расчётная партия. Сначала складываем потребность по tm_id,
-- затем один раз добавляем Тпз каждой производственной позиции. Единица результата:
-- человеко-минута. Закупки не дают трудозатрат; BOM lab5 здесь не прибавляется.
CREATE FUNCTION tr_to(p_id_el INT, p_q NUMERIC)
RETURNS TABLE(profession_category_id INT, qualification_id INT, total_time NUMERIC)
LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
DECLARE final_id INT;
BEGIN
    PERFORM lab6_check_quantity(p_q);
    final_id := lab6_validate_route(p_id_el);
    RETURN QUERY WITH demand AS (
        SELECT w.tm_id,sum(w.normalized_quantity*p_q) AS amount FROM lab6_walk(final_id) w GROUP BY w.tm_id
    )
    SELECT t.profession_category_id,t.qualification_id,sum(t.setup_time+t.run_time*d.amount)
    FROM demand d JOIN tm t ON t.tm_id=d.tm_id WHERE NOT t.is_purchase
    GROUP BY t.profession_category_id,t.qualification_id ORDER BY t.profession_category_id,t.qualification_id;
END;
$$;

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
    PERFORM lab6_copy_route(source.product_id, new_id);
    RETURN new_id;
END;
$$;

COMMIT;

