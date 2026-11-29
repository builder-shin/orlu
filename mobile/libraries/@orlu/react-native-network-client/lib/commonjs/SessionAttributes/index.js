"use strict";

Object.defineProperty(exports, "__esModule", {
  value: true
});
exports.upsertSessionAttributesField = exports.setSessionAttributesStableValues = exports.setSessionAttributesManifest = exports.setSessionAttributesEnabled = exports.removeSessionAttributesServer = exports.removeSessionAttributesField = exports.getSessionAttributesHeader = void 0;
var _NativeApiClient = _interopRequireDefault(require("../APIClient/NativeApiClient"));
function _interopRequireDefault(e) { return e && e.__esModule ? e : { default: e }; }
// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

const setSessionAttributesEnabled = (serverUrl, enabled) => {
  _NativeApiClient.default.setSessionAttributesEnabled(serverUrl, enabled);
};
exports.setSessionAttributesEnabled = setSessionAttributesEnabled;
const removeSessionAttributesServer = serverUrl => {
  _NativeApiClient.default.removeSessionAttributesServer(serverUrl);
};
exports.removeSessionAttributesServer = removeSessionAttributesServer;
const setSessionAttributesManifest = (serverUrl, manifest) => {
  _NativeApiClient.default.setSessionAttributesManifest(serverUrl, JSON.stringify(manifest));
};
exports.setSessionAttributesManifest = setSessionAttributesManifest;
const upsertSessionAttributesField = (serverUrl, field) => {
  _NativeApiClient.default.upsertSessionAttributesField(serverUrl, JSON.stringify(field));
};
exports.upsertSessionAttributesField = upsertSessionAttributesField;
const removeSessionAttributesField = (serverUrl, name) => {
  _NativeApiClient.default.removeSessionAttributesField(serverUrl, name);
};
exports.removeSessionAttributesField = removeSessionAttributesField;
const setSessionAttributesStableValues = values => {
  _NativeApiClient.default.setSessionAttributesStableValues(JSON.stringify(values));
};
exports.setSessionAttributesStableValues = setSessionAttributesStableValues;
const getSessionAttributesHeader = serverUrl => {
  return _NativeApiClient.default.getSessionAttributesHeader(serverUrl) ?? undefined;
};
exports.getSessionAttributesHeader = getSessionAttributesHeader;
//# sourceMappingURL=index.js.map