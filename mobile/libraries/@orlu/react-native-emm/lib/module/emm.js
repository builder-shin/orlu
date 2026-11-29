"use strict";

import { NativeEventEmitter, Platform } from 'react-native';
import { AuthenticationError, AuthenticationOutcome } from './types/authenticate';
import RNEmm from './emm-native';
const emitter = new NativeEventEmitter(RNEmm);
const OUTCOMES = [AuthenticationOutcome.Failed, AuthenticationOutcome.Cancelled, AuthenticationOutcome.Indeterminate];

// Unrecognised codes are indeterminate: we cannot claim the user failed.
const toAuthenticationError = error => {
  const code = error?.code;
  const outcome = OUTCOMES.find(value => value === code) ?? AuthenticationOutcome.Indeterminate;
  const message = error?.message;
  return new AuthenticationError(outcome, message);
};
const Emm = {
  addListener: callback => {
    return emitter.addListener('managedConfigChanged', config => {
      callback(config);
    });
  },
  authenticate: async opts => {
    const options = {
      reason: opts.reason || '',
      description: opts.description || '',
      fallback: opts.fallback ?? true,
      supressEnterPassword: opts.supressEnterPassword || false,
      blurOnAuthenticate: opts.blurOnAuthenticate || false
    };
    try {
      await RNEmm.authenticate(options);
      return true;
    } catch (error) {
      throw toAuthenticationError(error);
    }
  },
  getManagedConfig: () => RNEmm.getManagedConfig(),
  isDeviceSecured: async () => {
    try {
      const result = await RNEmm.deviceSecureWith();
      return result.face || result.fingerprint || result.passcode;
    } catch (error) {
      throw toAuthenticationError(error);
    }
  },
  openSecuritySettings: () => {
    if (Platform.OS === 'android') {
      RNEmm.openSecuritySettings();
    }
  },
  setAppGroupId: identifier => {
    if (Platform.OS === 'ios') {
      RNEmm.setAppGroupId(identifier);
    }
  },
  deviceSecureWith: function () {
    return RNEmm.deviceSecureWith();
  },
  enableBlurScreen: function (enabled) {
    return RNEmm.setBlurScreen(enabled);
  },
  applyBlurEffect: (radius = 8) => RNEmm.applyBlurEffect(radius),
  removeBlurEffect: () => RNEmm.removeBlurEffect(),
  exitApp: function () {
    RNEmm.exitApp();
  }
};
export default Emm;
//# sourceMappingURL=emm.js.map