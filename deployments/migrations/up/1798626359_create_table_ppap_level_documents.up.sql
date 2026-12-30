CREATE TABLE `ppap_level_documents` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `uuid` char(36) NOT NULL DEFAULT (uuid()) COMMENT 'Unique UUID for external identification of the PPAP level document',
  `document_name` varchar(150) NOT NULL,
  `level` enum('Level_1','Level_2','Level_3','Level_4','Level_5') NOT NULL,
  `is_mandatory` tinyint(1) NOT NULL DEFAULT '1',
  `status` enum('ACTIVE','INACTIVE') NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_ppap_level_documents_uuid` (`uuid`),
  UNIQUE KEY `uk_ppap_document_name_level` (`document_name`,`level`),
  KEY `idx_ppap_level_documents_name` (`document_name`),
  KEY `idx_ppap_level_documents_level` (`level`),
  KEY `idx_ppap_level_documents_status` (`status`),
  KEY `idx_ppap_level_documents_deleted_at` (`deleted_at`)
);