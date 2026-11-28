BEGIN;

-- Минимальный модуль ХО/СХД из er.dbml. Существующий каталог не изменяется.
CREATE TABLE ho_categories (
    category_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_id INT,
    CONSTRAINT ho_categories_parent_check CHECK (parent_id <> category_id),
    CONSTRAINT ho_categories_parent_fk FOREIGN KEY (parent_id)
        REFERENCES ho_categories(category_id) ON DELETE RESTRICT
);
CREATE INDEX ho_categories_parent_idx ON ho_categories(parent_id);

CREATE TABLE ho (
    ho_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id INT NOT NULL,
    name VARCHAR(100) NOT NULL,
    operation_date TIMESTAMPTZ NOT NULL,
    CONSTRAINT ho_id_category_uq UNIQUE (ho_id, category_id),
    CONSTRAINT ho_category_fk FOREIGN KEY (category_id)
        REFERENCES ho_categories(category_id) ON DELETE RESTRICT
);
CREATE INDEX ho_category_date_idx ON ho(category_id, operation_date, ho_id);

CREATE TABLE shd_categories (
    category_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_id INT,
    CONSTRAINT shd_categories_parent_check CHECK (parent_id <> category_id),
    CONSTRAINT shd_categories_parent_fk FOREIGN KEY (parent_id)
        REFERENCES shd_categories(category_id) ON DELETE RESTRICT
);
CREATE INDEX shd_categories_parent_idx ON shd_categories(parent_id);

CREATE TABLE shd (
    shd_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id INT NOT NULL,
    name VARCHAR(200) NOT NULL,
    CONSTRAINT shd_category_fk FOREIGN KEY (category_id)
        REFERENCES shd_categories(category_id) ON DELETE RESTRICT
);
CREATE INDEX shd_category_idx ON shd(category_id);

CREATE TABLE ho_class_role (
    role_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id INT NOT NULL,
    name VARCHAR(100) NOT NULL,
    CONSTRAINT ho_class_role_category_name_uq UNIQUE (category_id, name),
    CONSTRAINT ho_class_role_id_category_uq UNIQUE (role_id, category_id),
    CONSTRAINT ho_class_role_category_fk FOREIGN KEY (category_id)
        REFERENCES ho_categories(category_id) ON DELETE RESTRICT
);

CREATE TABLE ho_role_assignment (
    ho_id INT NOT NULL,
    category_id INT NOT NULL,
    role_id INT NOT NULL,
    shd_id INT,
    PRIMARY KEY (ho_id, role_id),
    CONSTRAINT ho_role_assignment_ho_fk FOREIGN KEY (ho_id, category_id)
        REFERENCES ho(ho_id, category_id) ON DELETE CASCADE,
    CONSTRAINT ho_role_assignment_role_fk FOREIGN KEY (role_id, category_id)
        REFERENCES ho_class_role(role_id, category_id) ON DELETE RESTRICT,
    CONSTRAINT ho_role_assignment_shd_fk FOREIGN KEY (shd_id)
        REFERENCES shd(shd_id) ON DELETE RESTRICT
);
CREATE INDEX ho_role_assignment_role_idx ON ho_role_assignment(role_id, category_id);
CREATE INDEX ho_role_assignment_shd_idx ON ho_role_assignment(shd_id);

-- Функции привязываются к search_path миграции: поддерживается как public,
-- так и отдельная схема интеграционных тестов. SECURITY DEFINER не используется.

-- Изменения структуры каждого небольшого классификатора сериализуются отдельно.
-- Это не блокировка всех записей ХО: обычные операции и переименования категорий
-- не запускают эти триггеры. OID отличает также таблицы разных тестовых схем.
CREATE FUNCTION lab4_lock_category_tree() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path FROM CURRENT
AS $$
BEGIN
    PERFORM pg_advisory_xact_lock(6006, TG_RELID::INTEGER);
    RETURN NULL;
END;
$$;

CREATE FUNCTION lab4_check_category_tree() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path FROM CURRENT
AS $$
DECLARE
    invalid_tree BOOLEAN;
BEGIN
    -- Проверяем итог всего SQL-оператора, включая многострочный INSERT/UPDATE.
    -- FOR UPDATE обнаружит устаревшие версии при REPEATABLE READ/SERIALIZABLE:
    -- транзакция завершится serialization_failure, а не пропустит новый цикл.
    EXECUTE format(
        'SELECT category_id FROM %I.%I ORDER BY category_id FOR UPDATE',
        TG_TABLE_SCHEMA, TG_TABLE_NAME
    );

    -- При старом снимке родитель, недавно добавленный другой транзакцией, может
    -- быть невидим обычному SELECT, хотя FK его видит. Такой перенос отклоняем.
    EXECUTE format(
        'SELECT EXISTS (
            SELECT 1 FROM %1$I.%2$I child
            LEFT JOIN %1$I.%2$I parent ON parent.category_id = child.parent_id
            WHERE child.parent_id IS NOT NULL AND parent.category_id IS NULL
        )', TG_TABLE_SCHEMA, TG_TABLE_NAME
    ) INTO invalid_tree;
    IF invalid_tree THEN
        RAISE EXCEPTION 'parent category is not visible; retry the transaction'
            USING ERRCODE = '23503';
    END IF;

    -- UNION (не UNION ALL) завершает обход даже при наличии цикла.
    EXECUTE format(
        'WITH RECURSIVE ancestors(origin_id, parent_id) AS (
            SELECT category_id, parent_id FROM %1$I.%2$I
            UNION
            SELECT a.origin_id, c.parent_id
            FROM ancestors a
            JOIN %1$I.%2$I c ON c.category_id = a.parent_id
        )
        SELECT EXISTS (
            SELECT 1 FROM ancestors WHERE origin_id = parent_id
        )', TG_TABLE_SCHEMA, TG_TABLE_NAME
    ) INTO invalid_tree;
    IF invalid_tree THEN
        RAISE EXCEPTION 'category hierarchy must not contain cycles'
            USING ERRCODE = '23514';
    END IF;
    RETURN NULL;
END;
$$;

CREATE TRIGGER ho_categories_lock_tree
BEFORE INSERT OR UPDATE OF category_id, parent_id ON ho_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_lock_category_tree();

CREATE TRIGGER ho_categories_check_tree
AFTER INSERT OR UPDATE OF category_id, parent_id ON ho_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_check_category_tree();

CREATE TRIGGER shd_categories_lock_tree
BEFORE INSERT OR UPDATE OF category_id, parent_id ON shd_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_lock_category_tree();

CREATE TRIGGER shd_categories_check_tree
AFTER INSERT OR UPDATE OF category_id, parent_id ON shd_categories
FOR EACH STATEMENT EXECUTE FUNCTION lab4_check_category_tree();

CREATE FUNCTION lab4_lock_ho_category(p_category_id INTEGER) RETURNS VOID
LANGUAGE plpgsql
SET search_path FROM CURRENT
AS $$
BEGIN
    -- Обновление без изменения значения берёт блокировку строки и создаёт
    -- новую MVCC-версию. В отличие от одного SELECT FOR UPDATE это не позволяет
    -- следующей транзакции REPEATABLE READ проверить роли/ХО по старому снимку.
    -- Триггеры иерархии не вызываются: category_id и parent_id не обновляются.
    UPDATE ho_categories SET name = name WHERE category_id = p_category_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'HO category % does not exist', p_category_id
            USING ERRCODE = '23503';
    END IF;
END;
$$;

CREATE FUNCTION lab4_guard_ho() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path FROM CURRENT
AS $$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF NEW.ho_id IS DISTINCT FROM OLD.ho_id
           OR NEW.category_id IS DISTINCT FROM OLD.category_id THEN
            RAISE EXCEPTION 'HO identifier and category cannot be changed'
                USING ERRCODE = '23514';
        END IF;
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        PERFORM lab4_lock_ho_category(OLD.category_id);
        RETURN OLD;
    END IF;

    PERFORM lab4_lock_ho_category(NEW.category_id);
    RETURN NEW;
END;
$$;

CREATE TRIGGER ho_guard
BEFORE INSERT OR UPDATE OR DELETE ON ho
FOR EACH ROW EXECUTE FUNCTION lab4_guard_ho();

CREATE FUNCTION lab4_guard_ho_class_role() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path FROM CURRENT
AS $$
DECLARE
    target_category INTEGER;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF NEW.role_id IS DISTINCT FROM OLD.role_id
           OR NEW.category_id IS DISTINCT FROM OLD.category_id THEN
            RAISE EXCEPTION 'role identifier and category cannot be changed'
                USING ERRCODE = '23514';
        END IF;
        -- Название можно исправлять, не меняя назначения.
        RETURN NEW;
    END IF;

    IF TG_OP = 'DELETE' THEN
        target_category := OLD.category_id;
    ELSE
        target_category := NEW.category_id;
    END IF;
    PERFORM lab4_lock_ho_category(target_category);
    IF EXISTS (SELECT 1 FROM ho WHERE category_id = target_category) THEN
        RAISE EXCEPTION 'roles of category % cannot change while it has HO', target_category
            USING ERRCODE = '23514';
    END IF;
    -- Минимальная модель не хранит историю удалённых ХО. Если все ХО категории
    -- удалены, её шаблон снова можно редактировать.
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER ho_class_role_guard
BEFORE INSERT OR UPDATE OR DELETE ON ho_class_role
FOR EACH ROW EXECUTE FUNCTION lab4_guard_ho_class_role();

CREATE FUNCTION lab4_create_ho_assignments() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path FROM CURRENT
AS $$
BEGIN
    -- Только роли точной категории; автоматического наследования нет.
    INSERT INTO ho_role_assignment(ho_id, category_id, role_id)
    SELECT NEW.ho_id, NEW.category_id, r.role_id
    FROM ho_class_role r
    WHERE r.category_id = NEW.category_id
    ORDER BY r.role_id;
    RETURN NEW;
END;
$$;

CREATE TRIGGER ho_create_assignments
AFTER INSERT ON ho
FOR EACH ROW EXECUTE FUNCTION lab4_create_ho_assignments();

CREATE FUNCTION lab4_guard_ho_assignment() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path FROM CURRENT
AS $$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF NEW.ho_id IS DISTINCT FROM OLD.ho_id
           OR NEW.category_id IS DISTINCT FROM OLD.category_id
           OR NEW.role_id IS DISTINCT FROM OLD.role_id THEN
            RAISE EXCEPTION 'assignment keys cannot be changed; update shd_id only'
                USING ERRCODE = '23514';
        END IF;
        RETURN NEW;
    END IF;

    -- Каскадное удаление разрешено: строка родительской ХО уже удалена.
    -- Для существующей ХО участник очищается через SET shd_id = NULL.
    IF EXISTS (SELECT 1 FROM ho WHERE ho_id = OLD.ho_id) THEN
        RAISE EXCEPTION 'clear shd_id instead of deleting an HO assignment'
            USING ERRCODE = '23514';
    END IF;
    RETURN OLD;
END;
$$;

CREATE TRIGGER ho_role_assignment_guard
BEFORE UPDATE OR DELETE ON ho_role_assignment
FOR EACH ROW EXECUTE FUNCTION lab4_guard_ho_assignment();

-- Операции задания оформлены как PostgreSQL-функции, вызываемые через SELECT.
-- Границы транзакции принадлежат вызывающему коду, внутреннего COMMIT нет.
CREATE FUNCTION ins_ho_class(p_name TEXT, p_parent_id INTEGER DEFAULT NULL)
RETURNS INTEGER
LANGUAGE sql VOLATILE
SET search_path FROM CURRENT
AS $$
    INSERT INTO ho_categories(name, parent_id)
    VALUES (p_name, p_parent_id)
    RETURNING category_id;
$$;

CREATE FUNCTION add_role_to_ho_class(p_category_id INTEGER, p_name TEXT)
RETURNS INTEGER
LANGUAGE sql VOLATILE
SET search_path FROM CURRENT
AS $$
    INSERT INTO ho_class_role(category_id, name)
    VALUES (p_category_id, p_name)
    RETURNING role_id;
$$;

-- Сокращённая сигнатура: номер, сумма и валюта исключены из согласованной модели.
CREATE FUNCTION ins_ho(p_category_id INTEGER, p_name TEXT, p_operation_date TIMESTAMPTZ)
RETURNS INTEGER
LANGUAGE sql VOLATILE
SET search_path FROM CURRENT
AS $$
    INSERT INTO ho(category_id, name, operation_date)
    VALUES (p_category_id, p_name, p_operation_date)
    RETURNING ho_id;
$$;

-- NULL снимает назначение. Несуществующая ХО/неподходящая роль -> P0002,
-- несуществующий СХД -> 23503 (FK). Один СХД может занимать разные роли.
CREATE FUNCTION set_ho_actor(p_ho_id INTEGER, p_role_id INTEGER, p_shd_id INTEGER DEFAULT NULL)
RETURNS VOID
LANGUAGE plpgsql
SET search_path FROM CURRENT
AS $$
BEGIN
    UPDATE ho_role_assignment
    SET shd_id = p_shd_id
    WHERE ho_id = p_ho_id AND role_id = p_role_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'role % is not defined for HO %', p_role_id, p_ho_id
            USING ERRCODE = 'P0002';
    END IF;
END;
$$;

-- По умолчанию точная категория, TRUE включает всех потомков. Неизвестная
-- категория возвращает пустой набор. Одна строка результата на одну ХО;
-- роли упорядочены по role_id, пустые назначения сохранены, без ролей -> [].
CREATE FUNCTION find_ho_by_class(p_category_id INTEGER, p_include_descendants BOOLEAN DEFAULT FALSE)
RETURNS TABLE (
    ho_id INTEGER,
    category_id INTEGER,
    name VARCHAR(100),
    operation_date TIMESTAMPTZ,
    roles JSONB
)
LANGUAGE sql STABLE
SET search_path FROM CURRENT
AS $$
    WITH RECURSIVE categories(category_id) AS (
        SELECT c.category_id FROM ho_categories c WHERE c.category_id = p_category_id
        UNION
        SELECT child.category_id
        FROM ho_categories child
        JOIN categories parent ON child.parent_id = parent.category_id
        WHERE p_include_descendants
    )
    SELECT h.ho_id, h.category_id, h.name, h.operation_date,
           COALESCE((
               SELECT jsonb_agg(
                   jsonb_build_object(
                       'role_id', r.role_id,
                       'name', r.name,
                       'shd_id', a.shd_id,
                       'shd_name', s.name,
                       'shd_category_id', s.category_id
                   ) ORDER BY r.role_id
               )
               FROM ho_role_assignment a
               JOIN ho_class_role r ON r.role_id = a.role_id
               LEFT JOIN shd s ON s.shd_id = a.shd_id
               WHERE a.ho_id = h.ho_id
           ), '[]'::JSONB) AS roles
    FROM ho h
    JOIN categories c ON c.category_id = h.category_id
    ORDER BY h.operation_date, h.ho_id;
$$;

COMMIT;
