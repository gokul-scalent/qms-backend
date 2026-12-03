-- Create the plants master table for the Plant Master feature.
-- Requires generated columns: MySQL 5.7+ or MariaDB 10.2+.
-- active_plant_code is NULL for soft-deleted rows, so its UNIQUE index only
-- applies to active plants and a deleted plant_code can be created again.
CREATE TABLE plants (
  id                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid              CHAR(36)        NOT NULL,
  plant_code        VARCHAR(50)     NOT NULL,
  plant_name        VARCHAR(150)    NOT NULL,
  description       TEXT            NULL,
  address           VARCHAR(255)    NULL,
  country           VARCHAR(100)    NULL,
  state             VARCHAR(100)    NULL,
  city              VARCHAR(100)    NULL,
  pincode           VARCHAR(20)     NULL,
  contact_person    VARCHAR(150)    NULL,
  contact_email     VARCHAR(150)    NULL,
  contact_number    VARCHAR(30)     NULL,
  status            VARCHAR(20)     NOT NULL DEFAULT 'ACTIVE',
  created_at        TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at        TIMESTAMP       NULL DEFAULT NULL,
  active_plant_code VARCHAR(50) GENERATED ALWAYS AS (IF(deleted_at IS NULL, plant_code, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_plants_uuid (uuid),
  UNIQUE KEY uq_plants_active_plant_code (active_plant_code),
  KEY idx_plants_plant_code (plant_code),
  KEY idx_plants_plant_name (plant_name),
  KEY idx_plants_status (status),
  KEY idx_plants_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
