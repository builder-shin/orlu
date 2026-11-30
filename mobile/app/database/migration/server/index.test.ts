// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {execFileSync} from 'node:child_process';

import migrations from '.';

test('version 25 removes only memberships missing a team key and preserves offline content', () => {
    const migration = migrations.sortedMigrations.find(({toVersion}) => toVersion === 25);
    expect(migration).toBeDefined();
    const sql = migration!.steps.map((step) => {
        if (step.type !== 'sql') {
            throw new Error('Expected a SQL migration');
        }
        return step.sql;
    }).join('\n');

    // Node 22.11 requires this flag to use its built-in SQLite driver.
    const result = execFileSync(process.execPath, ['--experimental-sqlite', '-e', `
        const {DatabaseSync} = require('node:sqlite');
        const db = new DatabaseSync(':memory:');
        db.exec(\`
            CREATE TABLE MyTeam (id PRIMARY KEY, roles);
            CREATE TABLE TeamMembership (id PRIMARY KEY, team_id, user_id);
            CREATE TABLE Post (id PRIMARY KEY, message);
            CREATE TABLE Draft (id PRIMARY KEY, message);
            INSERT INTO MyTeam VALUES ('team', 'team_user'), (NULL, ''), ('', '');
            INSERT INTO TeamMembership VALUES ('team-user', 'team', 'user'), ('null-user', NULL, 'user'), ('-user', '', 'user');
            INSERT INTO Post VALUES ('post', 'history');
            INSERT INTO Draft VALUES ('draft', 'unsent');
        \`);
        const migration = require('node:fs').readFileSync(0, 'utf8');
        db.exec(migration);
        db.exec(migration);
        const tables = ['MyTeam', 'TeamMembership', 'Post', 'Draft'];
        console.log(JSON.stringify(tables.map((table) => db.prepare('SELECT * FROM ' + table).all())));
    `], {input: sql, encoding: 'utf8'});

    expect(JSON.parse(result)).toEqual([
        [{id: 'team', roles: 'team_user'}],
        [{id: 'team-user', team_id: 'team', user_id: 'user'}],
        [{id: 'post', message: 'history'}],
        [{id: 'draft', message: 'unsent'}],
    ]);
});
