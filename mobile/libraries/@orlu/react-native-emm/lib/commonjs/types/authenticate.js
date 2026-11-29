"use strict";

Object.defineProperty(exports, "__esModule", {
  value: true
});
exports.AuthenticationOutcome = exports.AuthenticationError = void 0;
const AuthenticationOutcome = exports.AuthenticationOutcome = {
  /** A credential was offered and rejected. */
  Failed: 'E_AUTH_FAILED',
  /** Dismissed before any credential was evaluated. */
  Cancelled: 'E_CANCELLED',
  /** Could not be attempted; not a verdict about the user or the device. */
  Indeterminate: 'E_INDETERMINATE'
};
class AuthenticationError extends Error {
  constructor(outcome, message) {
    super(message ?? outcome);
    this.name = 'AuthenticationError';
    this.outcome = outcome;
  }
}
exports.AuthenticationError = AuthenticationError;
//# sourceMappingURL=authenticate.js.map