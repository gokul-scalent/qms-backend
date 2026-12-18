-- Replace the plants table with the location-id design: country_id, state_id and city_id reference
-- countries, states and cities; address is split in two lines; uuid, plant_code, description and
-- contact columns are removed. DESTRUCTIVE: existing plant rows are dropped (plant data could not be
-- converted, because the text country/state/city values have no ids). Requires the countries, states
-- and cities tables to exist (they are not created by a migration in this repository).
-- The development database already has this table; do not run this file against it.
DROP TABLE IF EXISTS plants;
CREATE TABLE plants (
  id             INT UNSIGNED  NOT NULL AUTO_INCREMENT,
  plant_name     VARCHAR(150)  NOT NULL,
  address_line_1 VARCHAR(255)  NULL,
  address_line_2 VARCHAR(255)  NULL,
  country_id     INT UNSIGNED  NOT NULL,
  state_id       INT UNSIGNED  NOT NULL,
  city_id        INT UNSIGNED  NOT NULL,
  pincode        VARCHAR(6)    NULL,
  status         ENUM('ACTIVE','INACTIVE') NOT NULL DEFAULT 'ACTIVE',
  created_at     DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     DATETIME      NULL ON UPDATE CURRENT_TIMESTAMP,
  deleted_at     DATETIME      NULL,
  PRIMARY KEY (id),
  KEY idx_plants_country_id (country_id),
  KEY idx_plants_state_id (state_id),
  KEY idx_plants_city_id (city_id),
  KEY idx_plants_status (status),
  KEY idx_plants_deleted_at (deleted_at),
  CONSTRAINT fk_plants_country_id FOREIGN KEY (country_id) REFERENCES countries (id) ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT fk_plants_state_id FOREIGN KEY (state_id) REFERENCES states (id) ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT fk_plants_city_id FOREIGN KEY (city_id) REFERENCES cities (id) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
