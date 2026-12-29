CREATE TABLE IF NOT EXISTS `guage_master` (
    `id` INT UNSIGNED NOT NULL AUTO_INCREMENT
        COMMENT 'Primary key; auto-incrementing gauge record ID',

    `uuid` CHAR(36) NOT NULL DEFAULT (UUID())
        COMMENT 'Unique UUID for external identification of the gauge record',

    `gauge_id` VARCHAR(60) NOT NULL
        COMMENT 'Unique business gauge number; format R/<BU or Plant Code>/<Gauge Code>/<Serial Number>',

    `guage_desc` VARCHAR(200) NOT NULL
        COMMENT 'Description or name of the gauge',

    `plant_id` INT UNSIGNED NOT NULL
        COMMENT 'Foreign key referencing the plant associated with the gauge',

    `bu_id` INT UNSIGNED NOT NULL
        COMMENT 'Foreign key referencing the business unit associated with the gauge',

    `gauge_type` ENUM('VARIABLE', 'ATTRIBUTE') NOT NULL
        COMMENT 'Type of gauge: VARIABLE or ATTRIBUTE',

    `go_nogo` ENUM('GO', 'NOGO', 'GO-NOGO') NOT NULL
        COMMENT 'Gauge classification: GO, NOGO, or GO-NOGO',

    `gauge_location` ENUM(
        'Incoming',
        'In-process',
        'Supplier',
        'Production'
    ) NOT NULL
        COMMENT 'Location or inspection stage where the gauge is used',

    `make` VARCHAR(200) DEFAULT NULL
        COMMENT 'Manufacturer or make of the gauge',

    `model` VARCHAR(200) DEFAULT NULL
        COMMENT 'Model number or model name of the gauge',

    `sr_no` VARCHAR(200) DEFAULT NULL
        COMMENT 'Manufacturer serial number of the gauge',

    `sandards` VARCHAR(200) DEFAULT NULL
        COMMENT 'Applicable measurement standards or reference standards for the gauge',

    `range` VARCHAR(200) DEFAULT NULL
        COMMENT 'Measurement range or operating range of the gauge',

    `l_c` VARCHAR(200) DEFAULT NULL
        COMMENT 'Least count or resolution of the gauge',

    `dept_id` INT UNSIGNED DEFAULT NULL
        COMMENT 'Foreign key referencing the department responsible for the gauge',

    `payment_conditions` ENUM(
        'Advanced Payment (2 Months)',
        'Advanced Payment (1 Month)',
        'Post Calibration Payment'
    ) DEFAULT NULL
        COMMENT 'Payment terms applicable to external gauge calibration services',

    `registration_date` DATETIME NOT NULL
        COMMENT 'Date and time when the gauge is registered; represents its initial calibration date',

    `gauge_status` ENUM(
        'IN_USE',
        'NOT IN USE',
        'IN_STOCK',
        'UNDER_CALIBRATION',
        'UNDER_MAINTENANCE'
    ) NOT NULL
        COMMENT 'Current operational status of the gauge',

    `remark` VARCHAR(200) DEFAULT NULL
        COMMENT 'Additional remarks or notes about the gauge',

    `calibration_frequency_months` INT UNSIGNED NOT NULL
        COMMENT 'Calibration frequency in months; supported values include 3, 6, 12, 18, and 24',

    `last_calibration_date` DATETIME NOT NULL
        COMMENT 'Date and time of the most recently completed calibration',

    `next_calibration_date` DATETIME NOT NULL
        COMMENT 'Next calibration due date, calculated using the last calibration date and calibration frequency',

    `maintenance_required` ENUM('YES', 'NO') NOT NULL
        COMMENT 'Indicates whether periodic maintenance is required for the gauge',

    `newly_purchased` ENUM('YES', 'NO') NOT NULL
        COMMENT 'Indicates whether the gauge is newly purchased',

    `purchase_remark` VARCHAR(500) DEFAULT NULL
        COMMENT 'Purchase-related remarks or additional information about the gauge procurement',

    `created_by` INT UNSIGNED NOT NULL
        COMMENT 'Foreign key referencing the user who created the gauge record',

    `updated_by` INT UNSIGNED NOT NULL
        COMMENT 'Foreign key referencing the user who last updated the gauge record',

    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        COMMENT 'Date and time when the record was created',

    `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP
        COMMENT 'Date and time when the record was last updated',

    `deleted_at` DATETIME DEFAULT NULL
        COMMENT 'Soft deletion timestamp; NULL indicates that the record is active',

    PRIMARY KEY (`id`),

    UNIQUE KEY `uk_guage_master_uuid` (`uuid`),
    UNIQUE KEY `uk_guage_master_gauge_id` (`gauge_id`),

    KEY `idx_guage_master_plant_id` (`plant_id`),
    KEY `idx_guage_master_bu_id` (`bu_id`),
    KEY `idx_guage_master_dept_id` (`dept_id`),
    KEY `idx_guage_master_created_by` (`created_by`),
    KEY `idx_guage_master_updated_by` (`updated_by`),
    KEY `idx_guage_master_next_calibration_date` (`next_calibration_date`),
    KEY `idx_guage_master_gauge_status` (`gauge_status`),

    CONSTRAINT `fk_guage_master_plant`
        FOREIGN KEY (`plant_id`) REFERENCES `plants` (`id`),

    CONSTRAINT `fk_guage_master_bu`
        FOREIGN KEY (`bu_id`) REFERENCES `business_units` (`id`),

    CONSTRAINT `fk_guage_master_dept`
        FOREIGN KEY (`dept_id`) REFERENCES `departments` (`id`),

    CONSTRAINT `fk_guage_master_created_by`
        FOREIGN KEY (`created_by`) REFERENCES `users` (`id`),

    CONSTRAINT `fk_guage_master_updated_by`
        FOREIGN KEY (`updated_by`) REFERENCES `users` (`id`)

) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci
  COMMENT='Master registry of gauges, including registration, classification, calibration details, and operational status';