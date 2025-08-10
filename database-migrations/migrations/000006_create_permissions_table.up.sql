CREATE TABLE permissions (
    id UUID NOT NULL PRIMARY KEY,
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(100) NOT NULL
); 