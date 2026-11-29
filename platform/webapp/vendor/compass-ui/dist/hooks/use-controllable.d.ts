import { ChangeEvent } from 'react';
/**
 * Handles the controlled/uncontrolled pattern for boolean inputs (checkbox, radio, switch).
 *
 * - If `controlled` is provided (not undefined), the component is controlled and the
 *   caller owns the value. Changes are forwarded to `onChange` only.
 * - If `controlled` is undefined, the component manages its own state, initialised
 *   from `defaultValue`.
 *
 * Returns `[value, handleChange]`.
 */
export declare function useControllable(controlled: boolean | undefined, defaultValue: boolean | undefined, onChange?: (e: ChangeEvent<HTMLInputElement>) => void): [boolean, (e: ChangeEvent<HTMLInputElement>) => void];
//# sourceMappingURL=use-controllable.d.ts.map