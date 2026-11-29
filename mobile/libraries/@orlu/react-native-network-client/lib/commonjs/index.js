"use strict";

Object.defineProperty(exports, "__esModule", {
  value: true
});
var _exportNames = {
  getOrCreateAPIClient: true,
  getOrCreateWebSocketClient: true,
  RetryTypes: true,
  WebSocketEvents: true,
  WebSocketReadyState: true
};
Object.defineProperty(exports, "RetryTypes", {
  enumerable: true,
  get: function () {
    return _NativeApiClient.RetryTypes;
  }
});
Object.defineProperty(exports, "WebSocketEvents", {
  enumerable: true,
  get: function () {
    return _NativeWebSocketClient.WebSocketEvents;
  }
});
Object.defineProperty(exports, "WebSocketReadyState", {
  enumerable: true,
  get: function () {
    return _NativeWebSocketClient.WebSocketReadyState;
  }
});
exports.default = void 0;
Object.defineProperty(exports, "getOrCreateAPIClient", {
  enumerable: true,
  get: function () {
    return _APIClient.getOrCreateAPIClient;
  }
});
Object.defineProperty(exports, "getOrCreateWebSocketClient", {
  enumerable: true,
  get: function () {
    return _WebSocketClient.getOrCreateWebSocketClient;
  }
});
var _GenericClient = _interopRequireDefault(require("./GenericClient"));
var _APIClient = require("./APIClient");
var _WebSocketClient = require("./WebSocketClient");
var _APIClient2 = require("./types/APIClient");
Object.keys(_APIClient2).forEach(function (key) {
  if (key === "default" || key === "__esModule") return;
  if (Object.prototype.hasOwnProperty.call(_exportNames, key)) return;
  if (key in exports && exports[key] === _APIClient2[key]) return;
  Object.defineProperty(exports, key, {
    enumerable: true,
    get: function () {
      return _APIClient2[key];
    }
  });
});
var _WebSocketClient2 = require("./types/WebSocketClient");
Object.keys(_WebSocketClient2).forEach(function (key) {
  if (key === "default" || key === "__esModule") return;
  if (Object.prototype.hasOwnProperty.call(_exportNames, key)) return;
  if (key in exports && exports[key] === _WebSocketClient2[key]) return;
  Object.defineProperty(exports, key, {
    enumerable: true,
    get: function () {
      return _WebSocketClient2[key];
    }
  });
});
var _SessionAttributes = require("./SessionAttributes");
Object.keys(_SessionAttributes).forEach(function (key) {
  if (key === "default" || key === "__esModule") return;
  if (Object.prototype.hasOwnProperty.call(_exportNames, key)) return;
  if (key in exports && exports[key] === _SessionAttributes[key]) return;
  Object.defineProperty(exports, key, {
    enumerable: true,
    get: function () {
      return _SessionAttributes[key];
    }
  });
});
var _NativeApiClient = require("./APIClient/NativeApiClient");
var _NativeWebSocketClient = require("./WebSocketClient/NativeWebSocketClient");
function _interopRequireDefault(e) { return e && e.__esModule ? e : { default: e }; }
// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
var _default = exports.default = _GenericClient.default;
//# sourceMappingURL=index.js.map