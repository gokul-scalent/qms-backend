INSERT INTO role_accesses (role_id, uri, method)
VALUES
(24, '/qms-core/ppap-level-document/list', 'GET'),
(24, '/qms-core/ppap-level-document/{id}', 'GET'),
(24, '/qms-core/ppap-level-document', 'POST'),
(24, '/qms-core/ppap-level-document/{id}', 'PATCH'),
(24, '/qms-core/ppap-level-document/{id}', 'DELETE'),
(24, '/qms-core/gauge-master/{uuid}', 'PATCH'),
(24, '/qms-core/gauge-master', 'POST');