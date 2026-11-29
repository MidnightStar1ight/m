BEGIN;

-- Одна строка product представляет конкретную версию продукта.
-- Старые продукты остаются редактируемыми черновиками; данные не переписываются.
ALTER TABLE product
    ADD COLUMN ei_id INT,
    ADD COLUMN base_product_id INT,
    ADD COLUMN previous_version_id INT,
    ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ADD COLUMN frozen_at TIMESTAMPTZ,
    ADD COLUMN change_description TEXT,
    ADD CONSTRAINT product_ei_fk FOREIGN KEY (ei_id) REFERENCES ei(ei_id) ON DELETE RESTRICT,
    ADD CONSTRAINT product_base_fk FOREIGN KEY (base_product_id) REFERENCES product(product_id) ON DELETE RESTRICT,
    ADD CONSTRAINT product_previous_fk FOREIGN KEY (previous_version_id) REFERENCES product(product_id) ON DELETE RESTRICT,
    ADD CONSTRAINT product_previous_version_uq UNIQUE (previous_version_id),
    ADD CONSTRAINT product_base_check CHECK (base_product_id <> product_id),
    ADD CONSTRAINT product_previous_check CHECK (previous_version_id <> product_id),
    ADD CONSTRAINT product_frozen_unit_check CHECK (frozen_at IS NULL OR (ei_id IS NOT NULL AND category_id IS NOT NULL)),
    ADD CONSTRAINT product_change_description_check CHECK (
        previous_version_id IS NULL OR NULLIF(btrim(change_description), '') IS NOT NULL
    );
CREATE INDEX product_ei_idx ON product(ei_id);
CREATE INDEX product_base_idx ON product(base_product_id);

CREATE TABLE product_specification (
    specification_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id INT NOT NULL,
    component_id INT NOT NULL,
    quantity NUMERIC(20,6) NOT NULL,
    for_quantity NUMERIC(20,6) NOT NULL DEFAULT 1,
    ei_id INT NOT NULL,
    CONSTRAINT product_specification_product_fk FOREIGN KEY (product_id)
        REFERENCES product(product_id) ON DELETE CASCADE,
    CONSTRAINT product_specification_component_fk FOREIGN KEY (component_id)
        REFERENCES product(product_id) ON DELETE RESTRICT,
    CONSTRAINT product_specification_ei_fk FOREIGN KEY (ei_id)
        REFERENCES ei(ei_id) ON DELETE RESTRICT,
    CONSTRAINT product_specification_component_uq UNIQUE (product_id, component_id),
    CONSTRAINT product_specification_self_check CHECK (product_id <> component_id),
    -- PostgreSQL NUMERIC допускает NaN: одного условия > 0 недостаточно.
    CONSTRAINT product_specification_quantity_check CHECK (quantity > 0 AND quantity < 'Infinity'::NUMERIC),
    CONSTRAINT product_specification_for_quantity_check CHECK (for_quantity > 0 AND for_quantity < 'Infinity'::NUMERIC)
);
CREATE INDEX product_specification_component_idx ON product_specification(component_id);
CREATE INDEX product_specification_ei_idx ON product_specification(ei_id);

-- Все функции привязаны к схеме применения миграции (в том числе тестовой).
-- Фиксация необратима. Изменение зафиксированного продукта требует новой версии.
CREATE FUNCTION lab5_guard_product() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE
    source product%ROWTYPE;
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.frozen_at IS NOT NULL THEN
            RAISE EXCEPTION 'frozen product cannot be deleted' USING ERRCODE = '23514';
        END IF;
        RETURN OLD;
    END IF;

    IF TG_OP = 'UPDATE' THEN
        IF NEW.product_id IS DISTINCT FROM OLD.product_id
           OR NEW.base_product_id IS DISTINCT FROM OLD.base_product_id
           OR NEW.previous_version_id IS DISTINCT FROM OLD.previous_version_id
           OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
            RAISE EXCEPTION 'product identity and origin cannot be changed' USING ERRCODE = '23514';
        END IF;
        IF OLD.frozen_at IS NOT NULL THEN
            IF NEW IS DISTINCT FROM OLD THEN
                RAISE EXCEPTION 'frozen product cannot be changed; create a new version' USING ERRCODE = '23514';
            END IF;
            RETURN NEW;
        END IF;
        IF NEW.frozen_at IS NOT NULL THEN
            -- Входящие компоненты уже зафиксированы триггером состава.
            IF NEW.ei_id IS NULL OR NEW.category_id IS NULL THEN
                RAISE EXCEPTION 'unit and category are required before freezing' USING ERRCODE = '23514';
            END IF;
            IF EXISTS (
                SELECT 1 FROM product_specification s JOIN product c ON c.product_id = s.component_id
                WHERE s.product_id = NEW.product_id
                  AND (c.frozen_at IS NULL OR c.ei_id IS DISTINCT FROM s.ei_id)
            ) THEN
                RAISE EXCEPTION 'all components must be frozen and use their own units' USING ERRCODE = '23514';
            END IF;
            NEW.frozen_at := statement_timestamp();
        END IF;
        RETURN NEW;
    END IF;

    IF NEW.frozen_at IS NOT NULL THEN
        RAISE EXCEPTION 'create a draft first, then freeze it' USING ERRCODE = '23514';
    END IF;
    IF NEW.base_product_id IS NOT NULL THEN
        SELECT * INTO source FROM product WHERE product_id = NEW.base_product_id;
        IF NOT FOUND THEN
            RAISE EXCEPTION 'base product does not exist' USING ERRCODE = '23503';
        END IF;
        IF source.frozen_at IS NULL THEN
            RAISE EXCEPTION 'base product must be frozen' USING ERRCODE = '23514';
        END IF;
    END IF;
    IF NEW.previous_version_id IS NOT NULL THEN
        SELECT * INTO source FROM product WHERE product_id = NEW.previous_version_id;
        IF NOT FOUND THEN
            RAISE EXCEPTION 'previous version does not exist' USING ERRCODE = '23503';
        END IF;
        IF source.frozen_at IS NULL OR NEW.base_product_id IS DISTINCT FROM source.base_product_id THEN
            RAISE EXCEPTION 'previous version must be frozen and belong to the same modification' USING ERRCODE = '23514';
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER product_lab5_guard
BEFORE INSERT OR UPDATE OR DELETE ON product
FOR EACH ROW EXECUTE FUNCTION lab5_guard_product();

CREATE FUNCTION lab5_touch_draft(p_product_id INT) RETURNS VOID
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
    -- MVCC-запись синхронизирует редактирование дочерних строк с фиксацией.
    -- При старом снимке REPEATABLE READ/SERIALIZABLE конкурентная запись даст 40001.
    UPDATE product SET name = name WHERE product_id = p_product_id AND frozen_at IS NULL;
    IF NOT FOUND THEN
        IF EXISTS (SELECT 1 FROM product WHERE product_id = p_product_id) THEN
            RAISE EXCEPTION 'frozen product data cannot be changed' USING ERRCODE = '23514';
        END IF;
        RAISE EXCEPTION 'product does not exist' USING ERRCODE = '23503';
    END IF;
END;
$$;

CREATE FUNCTION lab5_guard_specification() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE
    component product%ROWTYPE;
BEGIN
    IF TG_OP = 'DELETE' THEN
        -- Каскад удаления черновика: родитель уже отсутствует.
        IF EXISTS (SELECT 1 FROM product WHERE product_id = OLD.product_id) THEN
            PERFORM lab5_touch_draft(OLD.product_id);
        END IF;
        RETURN OLD;
    END IF;
    IF TG_OP = 'UPDATE' AND (
        NEW.specification_id IS DISTINCT FROM OLD.specification_id
        OR NEW.product_id IS DISTINCT FROM OLD.product_id
    ) THEN
        RAISE EXCEPTION 'specification identity and owning product cannot be changed' USING ERRCODE = '23514';
    END IF;
    PERFORM lab5_touch_draft(NEW.product_id);
    IF NOT EXISTS (SELECT 1 FROM product WHERE product_id = NEW.product_id AND ei_id IS NOT NULL) THEN
        RAISE EXCEPTION 'parent product needs a unit for for_quantity' USING ERRCODE = '23514';
    END IF;
    SELECT * INTO component FROM product WHERE product_id = NEW.component_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'component does not exist' USING ERRCODE = '23503';
    END IF;
    IF component.frozen_at IS NULL THEN
        RAISE EXCEPTION 'component must be a frozen product version' USING ERRCODE = '23514';
    END IF;
    IF NEW.ei_id IS DISTINCT FROM component.ei_id THEN
        RAISE EXCEPTION 'component unit must match its product unit; conversions are not implicit' USING ERRCODE = '23514';
    END IF;
    -- Циклы любой длины невозможны: меняется только черновик, а все его компоненты
    -- зафиксированы и никогда не ссылаются на черновики. Фиксация не добавляет рёбер.
    RETURN NEW;
END;
$$;

CREATE TRIGGER product_specification_guard
BEFORE INSERT OR UPDATE OR DELETE ON product_specification
FOR EACH ROW EXECUTE FUNCTION lab5_guard_specification();

-- Значения параметров и связи с enum также принадлежат версии продукта.
-- Определения общих справочников (классы, ЕИ, enum) здесь не версионируются.
CREATE FUNCTION lab5_guard_product_values() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE
    old_id INT;
    new_id INT;
    target_id INT;
BEGIN
    IF TG_OP <> 'INSERT' THEN old_id := OLD.product_id; END IF;
    IF TG_OP <> 'DELETE' THEN new_id := NEW.product_id; END IF;
    FOR target_id IN SELECT DISTINCT v FROM unnest(ARRAY[old_id, new_id]) v WHERE v IS NOT NULL ORDER BY v LOOP
        IF TG_OP = 'DELETE' AND NOT EXISTS (SELECT 1 FROM product WHERE product_id = target_id) THEN
            CONTINUE; -- ON DELETE CASCADE для удалённого черновика.
        END IF;
        PERFORM lab5_touch_draft(target_id);
    END LOOP;
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER product_parameter_value_lab5_guard
BEFORE INSERT OR UPDATE OR DELETE ON product_parameter_value
FOR EACH ROW EXECUTE FUNCTION lab5_guard_product_values();
CREATE TRIGGER product_enum_value_lab5_guard
BEFORE INSERT OR UPDATE OR DELETE ON product__enum_value
FOR EACH ROW EXECUTE FUNCTION lab5_guard_product_values();

CREATE FUNCTION freeze_product(p_id_prod INT) RETURNS VOID
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
    UPDATE product SET frozen_at = COALESCE(frozen_at, statement_timestamp()) WHERE product_id = p_id_prod;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'product % does not exist', p_id_prod USING ERRCODE = 'P0002';
    END IF;
END;
$$;

CREATE FUNCTION lab5_copy_product(p_source INT, p_name TEXT, p_change TEXT, p_modification BOOLEAN)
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

CREATE FUNCTION create_modification(p_id_base INT, p_name VARCHAR) RETURNS INT
LANGUAGE sql SET search_path FROM CURRENT AS $$
    SELECT lab5_copy_product(p_id_base, p_name, 'Modification of product ' || p_id_base, TRUE);
$$;

-- REGISTER_CHANGE создаёт новый черновик версии; исходный продукт не изменяется.
-- Клиент редактирует полученный product_id и затем вызывает FREEZE_PRODUCT.
-- UNIQUE(previous_version_id) делает цепь версий линейной; ответвления — модификации.
CREATE FUNCTION register_change(p_id_prod INT, p_change_desc TEXT) RETURNS INT
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE
    product_name TEXT;
BEGIN
    SELECT name INTO product_name FROM product WHERE product_id = p_id_prod;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'product % does not exist', p_id_prod USING ERRCODE = 'P0002';
    END IF;
    RETURN lab5_copy_product(p_id_prod, product_name, p_change_desc, FALSE);
END;
$$;

-- FIND_BOM исключает корень, сохраняет каждое вхождение компонента и его путь.
-- normalized_quantity — расход на одну единицу корня: произведение quantity/for_quantity
-- по пути. ЕИ каждой позиции совпадает с ЕИ компонента; неявной конвертации нет.
CREATE FUNCTION find_bom(p_id_prod INT)
RETURNS TABLE (
    specification_id INT, product_id INT, component_id INT, component_name VARCHAR(50),
    quantity NUMERIC, for_quantity NUMERIC, ei_id INT,
    depth INT, product_path INT[], normalized_quantity NUMERIC
)
LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM product p WHERE p.product_id = p_id_prod) THEN
        RAISE EXCEPTION 'product % does not exist', p_id_prod USING ERRCODE = 'P0002';
    END IF;
    RETURN QUERY
    WITH RECURSIVE bom AS (
        SELECT s.*, 1 AS level, ARRAY[s.product_id, s.component_id] AS path,
               s.quantity / s.for_quantity AS amount
        FROM product_specification s WHERE s.product_id = p_id_prod
        UNION ALL
        SELECT s.*, b.level + 1, b.path || s.component_id, b.amount * s.quantity / s.for_quantity
        FROM bom b JOIN product_specification s ON s.product_id = b.component_id
        WHERE NOT s.component_id = ANY(b.path)
    )
    SELECT b.specification_id, b.product_id, b.component_id, c.name,
           b.quantity, b.for_quantity, b.ei_id, b.level, b.path, b.amount
    FROM bom b JOIN product c ON c.product_id = b.component_id
    ORDER BY b.path;
END;
$$;

-- Расход считается по конечным компонентам (листьям), чтобы не считать одновременно
-- сборку и её содержимое. Если корень сам лист, результат — сам корень в количестве p_q.
-- Одинаковые компоненты из разных ветвей суммируются. Фильтр класса применяется ПОСЛЕ
-- обхода, иначе можно потерять подходящие материалы внутри сборки другого класса.
-- p_include_descendants включает выбранный класс и все подклассы; без класса запрещён.
-- Черновик корня допускается для предварительного расчёта. Его компоненты уже неизменны.
CREATE FUNCTION calc_bom(p_id_prod INT, p_q NUMERIC, p_category_id INT DEFAULT NULL, p_include_descendants BOOLEAN DEFAULT FALSE)
RETURNS TABLE (component_id INT, component_name VARCHAR(50), category_id INT, ei_id INT, total_quantity NUMERIC)
LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
DECLARE
    root_unit INT;
BEGIN
    IF p_q IS NULL OR NOT (p_q > 0 AND p_q < 'Infinity'::NUMERIC) THEN
        RAISE EXCEPTION 'requested quantity must be finite and positive' USING ERRCODE = '23514';
    END IF;
    IF p_include_descendants IS NULL OR (p_include_descendants AND p_category_id IS NULL) THEN
        RAISE EXCEPTION 'include_descendants requires a category' USING ERRCODE = '23514';
    END IF;
    SELECT p.ei_id INTO root_unit FROM product p WHERE p.product_id = p_id_prod;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'product % does not exist', p_id_prod USING ERRCODE = 'P0002';
    END IF;
    IF root_unit IS NULL THEN
        RAISE EXCEPTION 'root product needs a unit' USING ERRCODE = '23514';
    END IF;
    IF p_category_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM product_categories c WHERE c.category_id = p_category_id) THEN
        RAISE EXCEPTION 'category % does not exist', p_category_id USING ERRCODE = 'P0002';
    END IF;
    RETURN QUERY
    WITH RECURSIVE classes AS (
        SELECT c.category_id FROM product_categories c WHERE c.category_id = p_category_id
        UNION
        SELECT c.category_id FROM product_categories c JOIN classes parent ON c.parent_id = parent.category_id
        WHERE p_include_descendants
    ), amounts AS (
        SELECT p.product_id AS id, p_q AS amount, ARRAY[p.product_id] AS path
        FROM product p WHERE p.product_id = p_id_prod
        UNION ALL
        SELECT s.component_id, a.amount * s.quantity / s.for_quantity, a.path || s.component_id
        FROM amounts a JOIN product_specification s ON s.product_id = a.id
        WHERE NOT s.component_id = ANY(a.path)
    )
    SELECT p.product_id, p.name, p.category_id, p.ei_id, sum(a.amount)
    FROM amounts a JOIN product p ON p.product_id = a.id
    WHERE NOT EXISTS (SELECT 1 FROM product_specification s WHERE s.product_id = p.product_id)
      AND (p_category_id IS NULL OR p.category_id IN (SELECT c.category_id FROM classes c))
    GROUP BY p.product_id, p.name, p.category_id, p.ei_id
    ORDER BY p.product_id;
END;
$$;

-- Для отчёта по классам нельзя складывать разные ЕИ в одно число.
CREATE FUNCTION calc_bom_by_class(p_id_prod INT, p_q NUMERIC, p_category_id INT DEFAULT NULL, p_include_descendants BOOLEAN DEFAULT FALSE)
RETURNS TABLE (category_id INT, ei_id INT, total_quantity NUMERIC)
LANGUAGE sql STABLE SET search_path FROM CURRENT AS $$
    SELECT c.category_id, c.ei_id, sum(c.total_quantity)
    FROM calc_bom(p_id_prod, p_q, p_category_id, p_include_descendants) c
    GROUP BY c.category_id, c.ei_id ORDER BY c.category_id, c.ei_id;
$$;

COMMIT;
