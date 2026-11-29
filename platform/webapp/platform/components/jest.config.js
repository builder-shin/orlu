// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

/** @type {import('jest').Config} */

const config = {
    moduleDirectories: ['src', 'node_modules'],
    testEnvironment: 'jsdom',
    testPathIgnorePatterns: ['/node_modules/', '/.rollup.cache/', '/dist/'],
    clearMocks: true,
    moduleNameMapper: {
        '^@orlu/(components)$': '<rootDir>/../platform/$1/src',
        '^@orlu/(client)$': '<rootDir>/../platform/$1/src',
        '^@orlu/(types)/(.*)$': '<rootDir>/../platform/$1/src/$2',
        '^.+\\.(css|scss)$': 'identity-obj-proxy',
    },
    moduleFileExtensions: ['ts', 'tsx', 'js', 'jsx'],
    setupFilesAfterEnv: ['<rootDir>/setup_jest.ts'],
    collectCoverageFrom: [
        'src/**/*.{js,jsx,ts,tsx}',
    ],
    coveragePathIgnorePatterns: [
        '/node_modules/',
        '/.rollup.cache/',
        '/dist/',
    ],
    coverageReporters: ['json', 'lcov', 'text-summary'],
};

module.exports = config;
