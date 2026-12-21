-- Create the business_units table for the BU Master feature.
-- Requires generated columns: MySQL 5.7+ or MariaDB 10.2+.
-- active_code is NULL for soft-deleted rows, so its UNIQUE index only applies
-- to active business units and a deleted code can be created again.
CREATE TABLE business_units (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid        CHAR(36)        NOT NULL,
  plant_id    BIGINT UNSIGNED NOT NULL,
  code        VARCHAR(50)     NOT NULL,
  name        VARCHAR(150)    NOT NULL,
  description TEXT            NULL,
  status      VARCHAR(20)     NOT NULL DEFAULT 'ACTIVE',
  created_at  TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at  TIMESTAMP       NULL DEFAULT NULL,
  active_code VARCHAR(50) GENERATED ALWAYS AS (IF(deleted_at IS NULL, code, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_business_units_uuid (uuid),
  UNIQUE KEY uq_business_units_active_code (active_code),
  KEY idx_business_units_plant_id (plant_id),
  KEY idx_business_units_code (code),
  KEY idx_business_units_name (name),
  KEY idx_business_units_status (status),
  KEY idx_business_units_deleted_at (deleted_at),
  CONSTRAINT fk_business_units_plant FOREIGN KEY (plant_id) REFERENCES plants (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
