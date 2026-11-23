// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {ORLU_ALIAS, ORLU_PORT} from './constants';

// Test-oriented MM_* config the Orlu server container starts with by default,
// merged under testConfig.serverEnv (MM_ENV) so callers can still override any of it.
//
// SiteURL defaults to the Docker network alias but, unlike structuralEnv() in
// orlu_container.ts, lives at this overridable tier so pw.ensureSiteUrl() can flip it
// to a host-reachable URL via restart when a spec needs one.
export const SERVER_ENV_BASELINE: Record<string, string> = {
    MM_SERVICEENVIRONMENT: 'test',
    MM_CLUSTERSETTINGS_READONLYCONFIG: 'false',
    MM_CONNECTEDWORKSPACESSETTINGS_ENABLEREMOTECLUSTERSERVICE: 'true',
    MM_CONNECTEDWORKSPACESSETTINGS_ENABLESHAREDWORKSPACES: 'true',
    MM_LOGSETTINGS_CONSOLELEVEL: 'DEBUG',
    MM_LOGSETTINGS_ENABLEDIAGNOSTICS: 'false',
    MM_PLUGINSETTINGS_ENABLEUPLOADS: 'true',
    MM_SERVICESETTINGS_ALLOWCORSFROM: '*',
    MM_SERVICESETTINGS_ALLOWEDUNTRUSTEDINTERNALCONNECTIONS: 'keycloak elasticsearch opensearch minio azurite webhook',
    MM_SERVICESETTINGS_ENABLELOCALMODE: 'true',
    MM_SERVICESETTINGS_ENABLESECURITYFIXALERT: 'false',
    MM_SERVICESETTINGS_ENABLETESTING: 'true',
    MM_SERVICESETTINGS_SITEURL: `http://${ORLU_ALIAS}:${ORLU_PORT}`,
};
