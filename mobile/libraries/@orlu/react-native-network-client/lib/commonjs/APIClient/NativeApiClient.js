"use strict";

Object.defineProperty(exports, "__esModule", {
  value: true
});
exports.default = exports.RetryTypes = exports.ApiClientEvents = void 0;
var _reactNative = require("react-native");
let RetryTypes = exports.RetryTypes = /*#__PURE__*/function (RetryTypes) {
  RetryTypes["EXPONENTIAL_RETRY"] = "exponential";
  RetryTypes["LINEAR_RETRY"] = "linear";
  return RetryTypes;
}({});
let ApiClientEvents = exports.ApiClientEvents = /*#__PURE__*/function (ApiClientEvents) {
  ApiClientEvents["DOWNLOAD_PROGRESS"] = "ApiClient-DownloadProgress";
  ApiClientEvents["UPLOAD_PROGRESS"] = "ApiClient-UploadProgress";
  ApiClientEvents["CLIENT_ERROR"] = "ApiClient-Error";
  return ApiClientEvents;
}({});
var _default = exports.default = _reactNative.TurboModuleRegistry.get("ApiClient");
//# sourceMappingURL=NativeApiClient.js.map