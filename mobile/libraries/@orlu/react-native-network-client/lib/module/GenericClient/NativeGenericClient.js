"use strict";

import { TurboModuleRegistry } from "react-native";
var RetryTypes = /*#__PURE__*/function (RetryTypes) {
  RetryTypes["EXPONENTIAL_RETRY"] = "exponential";
  RetryTypes["LINEAR_RETRY"] = "linear";
  return RetryTypes;
}(RetryTypes || {});
export default TurboModuleRegistry.get("GenericClient");
//# sourceMappingURL=NativeGenericClient.js.map