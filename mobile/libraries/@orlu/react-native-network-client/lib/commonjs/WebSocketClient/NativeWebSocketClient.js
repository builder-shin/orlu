"use strict";

Object.defineProperty(exports, "__esModule", {
  value: true
});
exports.default = exports.WebSocketReadyState = exports.WebSocketEvents = void 0;
var _reactNative = require("react-native");
let WebSocketEvents = exports.WebSocketEvents = /*#__PURE__*/function (WebSocketEvents) {
  WebSocketEvents["OPEN_EVENT"] = "WebSocketClient-Open";
  WebSocketEvents["CLOSE_EVENT"] = "WebSocketClient-Close";
  WebSocketEvents["ERROR_EVENT"] = "WebSocketClient-Error";
  WebSocketEvents["MESSAGE_EVENT"] = "WebSocketClient-Message";
  WebSocketEvents["READY_STATE_EVENT"] = "WebSocketClient-ReadyState";
  return WebSocketEvents;
}({});
let WebSocketReadyState = exports.WebSocketReadyState = /*#__PURE__*/function (WebSocketReadyState) {
  WebSocketReadyState[WebSocketReadyState["CONNECTING"] = 0] = "CONNECTING";
  WebSocketReadyState[WebSocketReadyState["OPEN"] = 1] = "OPEN";
  WebSocketReadyState[WebSocketReadyState["CLOSING"] = 2] = "CLOSING";
  WebSocketReadyState[WebSocketReadyState["CLOSED"] = 3] = "CLOSED";
  return WebSocketReadyState;
}({});
var _default = exports.default = _reactNative.TurboModuleRegistry.get("WebSocketClient");
//# sourceMappingURL=NativeWebSocketClient.js.map