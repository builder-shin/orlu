// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {execFileSync} from 'node:child_process';
import {mkdtempSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';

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

test('version 26 adds only the durable read-only marker with the false default for existing channels', () => {
    const migration = migrations.sortedMigrations.find(({toVersion}) => toVersion === 26);
    expect(migration?.steps).toEqual([{
        type: 'add_columns',
        table: 'Channel',
        columns: [{name: 'account_deletion_read_only', type: 'boolean'}],
    }]);
});

test('version 25 SQLite rows survive migration and the read-only value survives reopening', () => {
    const migration = migrations.sortedMigrations.find(({toVersion}) => toVersion === 26)!;
    const dir = mkdtempSync(join(tmpdir(), 'orlu-schema-test-'));
    try {
        const result = execFileSync(process.execPath, ['--experimental-sqlite', '-e', `
            const {DatabaseSync} = require('node:sqlite');
            const {encodeMigrationSteps} = require('@nozbe/watermelondb/adapters/sqlite/encodeSchema');
            const path = process.argv[1];
            let db = new DatabaseSync(path);
            db.exec("create table Channel(id primary key); insert into Channel values('dm'),('regular');" +
                "create table Post(id primary key, message); insert into Post values('reply','kept');" +
                "create table Draft(id primary key, message); insert into Draft values('draft','unsent');" +
                "pragma user_version=25");
            db.exec(encodeMigrationSteps(JSON.parse(require('node:fs').readFileSync(0, 'utf8'))));
            db.exec('pragma user_version=26');
            const defaults = db.prepare('select account_deletion_read_only from Channel order by id').all();
            db.exec("update Channel set account_deletion_read_only=1 where id='dm'");
            db.close();
            db = new DatabaseSync(path);
            const read = (sql) => db.prepare(sql).all();
            console.log(JSON.stringify([defaults,read('select * from Channel order by id'),read('select * from Post'),read('select * from Draft')]));
            db.close();
        `, join(dir, 'server.db')], {input: JSON.stringify(migration.steps), encoding: 'utf8', cwd: process.cwd()});
        expect(JSON.parse(result)).toEqual([
            [{account_deletion_read_only: 0}, {account_deletion_read_only: 0}],
            [{id: 'dm', account_deletion_read_only: 1}, {id: 'regular', account_deletion_read_only: 0}],
            [{id: 'reply', message: 'kept'}], [{id: 'draft', message: 'unsent'}],
        ]);
    } finally {
        rmSync(dir, {recursive: true, force: true});
    }
});
