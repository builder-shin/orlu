"use strict";

import { TurboModuleRegistry } from "react-native";
export let WebSocketEvents = /*#__PURE__*/function (WebSocketEvents) {
  WebSocketEvents["OPEN_EVENT"] = "WebSocketClient-Open";
  WebSocketEvents["CLOSE_EVENT"] = "WebSocketClient-Close";
  WebSocketEvents["ERROR_EVENT"] = "WebSocketClient-Error";
  WebSocketEvents["MESSAGE_EVENT"] = "WebSocketClient-Message";
  WebSocketEvents["READY_STATE_EVENT"] = "WebSocketClient-ReadyState";
  return WebSocketEvents;
}({});
export let WebSocketReadyState = /*#__PURE__*/function (WebSocketReadyState) {
  WebSocketReadyState[WebSocketReadyState["CONNECTING"] = 0] = "CONNECTING";
  WebSocketReadyState[WebSocketReadyState["OPEN"] = 1] = "OPEN";
  WebSocketReadyState[WebSocketReadyState["CLOSING"] = 2] = "CLOSING";
  WebSocketReadyState[WebSocketReadyState["CLOSED"] = 3] = "CLOSED";
  return WebSocketReadyState;
}({});
export default TurboModuleRegistry.get("WebSocketClient");
//# sourceMappingURL=NativeWebSocketClient.js.map