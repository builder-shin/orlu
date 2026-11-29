"use strict";

Object.defineProperty(exports, "__esModule", {
  value: true
});
exports.default = void 0;
var _reactNative = require("react-native");
var RetryTypes = /*#__PURE__*/function (RetryTypes) {
  RetryTypes["EXPONENTIAL_RETRY"] = "exponential";
  RetryTypes["LINEAR_RETRY"] = "linear";
  return RetryTypes;
}(RetryTypes || {});
var _default = exports.default = _reactNative.TurboModuleRegistry.get("GenericClient");
//# sourceMappingURL=NativeGenericClient.js.map