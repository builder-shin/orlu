"use strict";

import { TurboModuleRegistry } from "react-native";
export let RetryTypes = /*#__PURE__*/function (RetryTypes) {
  RetryTypes["EXPONENTIAL_RETRY"] = "exponential";
  RetryTypes["LINEAR_RETRY"] = "linear";
  return RetryTypes;
}({});
export let ApiClientEvents = /*#__PURE__*/function (ApiClientEvents) {
  ApiClientEvents["DOWNLOAD_PROGRESS"] = "ApiClient-DownloadProgress";
  ApiClientEvents["UPLOAD_PROGRESS"] = "ApiClient-UploadProgress";
  ApiClientEvents["CLIENT_ERROR"] = "ApiClient-Error";
  return ApiClientEvents;
}({});
export default TurboModuleRegistry.get("ApiClient");
//# sourceMappingURL=NativeApiClient.js.map