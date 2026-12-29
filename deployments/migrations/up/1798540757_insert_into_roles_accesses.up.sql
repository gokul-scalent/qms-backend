
INSERT INTO `qmsdb`.`role_accesses` (`role_id`, `uri`, `method`)
VALUES
(1, '/qms-core/plant/list', 'GET'),
(1, '/qms-core/plant/{id}', 'GET'),
(1, '/qms-core/plant/{id}', 'PATCH'),
(1, '/qms-core/plant/{id}', 'DELETE'),
(1, '/qms-core/plant', 'POST'),

(24, '/qms-core/business-unit/', 'POST'),
(24, '/qms-core/business-unit/list', 'GET'),
(24, '/qms-core/business-unit/{id}', 'GET'),
(24, '/qms-core/business-unit/{id}', 'PATCH'),
(24, '/qms-core/business-unit/{id}', 'PUT'),
(24, '/qms-core/business-unit/{id}', 'DELETE'),

(24, '/qms-core/product', 'POST'),
(24, '/qms-core/product/list', 'GET'),
(24, '/qms-core/product/{id}', 'GET'),
(24, '/qms-core/product/{id}', 'DELETE'),
(24, '/qms-core/product/{id}', 'PATCH'),

(24, '/qms-core/department/list', 'GET'),
(24, '/qms-core/department/{id}', 'GET'),
(24, '/qms-core/department', 'POST'),
(24, '/qms-core/department/{id}', 'PATCH'),
(24, '/qms-core/department/{id}', 'DELETE'),

(24, '/qms-core/manufacturing-line/list', 'GET'),
(24, '/qms-core/manufacturing-line/{id}', 'GET'),
(24, '/qms-core/manufacturing-line', 'POST'),
(24, '/qms-core/manufacturing-line/{id}', 'PATCH'),
(24, '/qms-core/manufacturing-line/{id}', 'DELETE'),

(24, '/qms-core/document-category-master/list', 'GET'),
(24, '/qms-core/document-category-master/{id}', 'GET'),
(24, '/qms-core/document-category-master', 'POST'),
(24, '/qms-core/document-category-master/{id}', 'PATCH'),
(24, '/qms-core/document-category-master/{id}', 'DELETE'),

(24, '/qms-core/gauge-master/list', 'GET'),
(24, '/qms-core/gauge-master/{uuid}', 'GET'),
(24, '/qms-core/gauge-master/{uuid}', 'DELETE');
