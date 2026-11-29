"use strict";

// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import NativeApiClient from "../APIClient/NativeApiClient";
export const setSessionAttributesEnabled = (serverUrl, enabled) => {
  NativeApiClient.setSessionAttributesEnabled(serverUrl, enabled);
};
export const removeSessionAttributesServer = serverUrl => {
  NativeApiClient.removeSessionAttributesServer(serverUrl);
};
export const setSessionAttributesManifest = (serverUrl, manifest) => {
  NativeApiClient.setSessionAttributesManifest(serverUrl, JSON.stringify(manifest));
};
export const upsertSessionAttributesField = (serverUrl, field) => {
  NativeApiClient.upsertSessionAttributesField(serverUrl, JSON.stringify(field));
};
export const removeSessionAttributesField = (serverUrl, name) => {
  NativeApiClient.removeSessionAttributesField(serverUrl, name);
};
export const setSessionAttributesStableValues = values => {
  NativeApiClient.setSessionAttributesStableValues(JSON.stringify(values));
};
export const getSessionAttributesHeader = serverUrl => {
  return NativeApiClient.getSessionAttributesHeader(serverUrl) ?? undefined;
};
//# sourceMappingURL=index.js.map