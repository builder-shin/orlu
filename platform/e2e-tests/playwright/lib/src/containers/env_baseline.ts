// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {ORLU_ALIAS, ORLU_PORT} from './constants';

// Test-oriented MM_* config the Orlu server container starts with by default,
// merged under testConfig.serverEnv (ORLU_ENV) so callers can still override any of it.
//
// SiteURL defaults to the Docker network alias but, unlike structuralEnv() in
// orlu_container.ts, lives at this overridable tier so pw.ensureSiteUrl() can flip it
// to a host-reachable URL via restart when a spec needs one.
export const SERVER_ENV_BASELINE: Record<string, string> = {
    ORLU_SERVICEENVIRONMENT: 'test',
    ORLU_CLUSTERSETTINGS_READONLYCONFIG: 'false',
    ORLU_CONNECTEDWORKSPACESSETTINGS_ENABLEREMOTECLUSTERSERVICE: 'true',
    ORLU_CONNECTEDWORKSPACESSETTINGS_ENABLESHAREDWORKSPACES: 'true',
    ORLU_LOGSETTINGS_CONSOLELEVEL: 'DEBUG',
    ORLU_LOGSETTINGS_ENABLEDIAGNOSTICS: 'false',
    ORLU_PLUGINSETTINGS_ENABLEUPLOADS: 'true',
    ORLU_SERVICESETTINGS_ALLOWCORSFROM: '*',
    ORLU_SERVICESETTINGS_ALLOWEDUNTRUSTEDINTERNALCONNECTIONS: 'keycloak elasticsearch opensearch minio azurite webhook',
    ORLU_SERVICESETTINGS_ENABLELOCALMODE: 'true',
    ORLU_SERVICESETTINGS_ENABLESECURITYFIXALERT: 'false',
    ORLU_SERVICESETTINGS_ENABLETESTING: 'true',
    ORLU_SERVICESETTINGS_SITEURL: `http://${ORLU_ALIAS}:${ORLU_PORT}`,
};
