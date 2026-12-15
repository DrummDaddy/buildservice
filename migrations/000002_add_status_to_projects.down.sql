CREATE TABLE projects_backup (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL
);
INSERT INTO projects_backup SELECT id, name FROM projects;
DROP TABLE projects;
ALTER TABLE projects_backup RENAME TO projects;