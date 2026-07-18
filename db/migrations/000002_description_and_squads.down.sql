DROP INDEX IF EXISTS idx_activities_person_date;
DROP INDEX IF EXISTS idx_activities_week;

DROP TABLE IF EXISTS squad_members;
DROP TABLE IF EXISTS squads;

ALTER TABLE activities RENAME COLUMN description TO jira_desc;
