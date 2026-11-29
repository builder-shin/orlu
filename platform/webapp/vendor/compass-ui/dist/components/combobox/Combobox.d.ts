import { ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type ComboboxSize = 'small' | 'medium' | 'large';
export type ComboboxOption = {
    value: string;
    /** Kept as `string`: the default filter, create-row matching, and the single-select input text all read it. */
    label: string;
    disabled?: boolean;
    /** Leading content for the list row (icon or avatar node). */
    leadingVisual?: ReactNode;
    /** Avatar for chips / list when a photo is preferred over `leadingVisual`. */
    leadingAvatar?: {
        src: string;
        alt: string;
    };
    /** Accepts translated nodes. */
    secondaryLabel?: ReactNode;
};
export interface ComboboxProps {
    options: ComboboxOption[];
    /** When true, selected values render as removable chips. Default: false. */
    multiple?: boolean;
    value?: string | string[] | null;
    defaultValue?: string | string[] | null;
    onChange?: (value: string | string[] | null) => void;
    inputValue?: string;
    defaultInputValue?: string;
    onInputChange?: (value: string) => void;
    label?: ReactNode;
    placeholder?: string;
    leadingIcon?: ReactNode;
    size?: ComboboxSize;
    invalid?: boolean;
    disabled?: boolean;
    /**
     * Client-side filter. `true` (default) matches labels case-insensitively.
     * `false` shows all options (caller filters via `inputValue` / `onInputChange`).
     */
    filter?: boolean | ((option: ComboboxOption, query: string) => boolean);
    /** Shown when there are no rows to pick from. Default: "No results". */
    emptyMessage?: ReactNode;
    /**
     * When true, the menu shows a loading row (with Spinner) in place of the
     * empty message. Set while async results are in flight.
     */
    loading?: boolean;
    /** Loading row text. Default: "Loading…". */
    loadingMessage?: ReactNode;
    /**
     * Option objects for the current value(s), used for chips and the
     * single-select label when a value is missing from `options` (e.g. an async
     * search that no longer returns it, or values preselected on load). Values
     * found in `options` resolve from there first.
     */
    selectedOptions?: ComboboxOption[];
    /**
     * When true, typed text that matches no option offers a create row. Created
     * values not found in `options` or `selectedOptions` display their raw value
     * as the label.
     */
    creatable?: boolean;
    /**
     * Called with the trimmed input when the create row is chosen. When set, the
     * host owns adding the value (`onChange` is not called). When omitted, the
     * input is committed as the value through `onChange`.
     */
    onCreateOption?: (inputValue: string) => void;
    /** Create row label. Default: `Create "{inputValue}"`. */
    formatCreateLabel?: (inputValue: string) => ReactNode;
    /**
     * Single mode: when a value is set, shows a clear button inside the control
     * that calls `onChange(null)`. Ignored with `multiple` (chips have their own
     * remove control). Default: false.
     */
    clearable?: boolean;
    /** Accessible name for the clear button. Default: "Clear". */
    clearLabel?: string;
    /** Extra attributes for the clear button (e.g. `data-testid`). */
    clearButtonProps?: BuiltInButtonProps;
    /**
     * Accessible name for the chip group in `multiple` mode. Default:
     * `{label} selections` when `label` is a string, otherwise "Selected".
     */
    selectionsLabel?: string;
    /**
     * Accessible name for the options list when `label` isn't a string and no
     * `aria-label` is set. Default: "Options".
     */
    listboxLabel?: string;
    className?: string;
    id?: string;
    'aria-label'?: string;
    /** Portal mount node for the menu; defaults to `document.body`. */
    portalContainer?: HTMLElement | null;
    /** Stacking order for the portaled menu. */
    zIndex?: number;
}
/**
 * { value: 'town-square', label: 'Town Square' }, { value: 'off-topic', label: 'Off-Topic'
 * }, { value: 'design', label: 'Design' }, { value: 'engineering', label: 'Engineering' }, {
 * value: 'releases', label: 'Releases' }, ];
 */
declare const Combobox: import('react').ForwardRefExoticComponent<ComboboxProps & import('react').RefAttributes<HTMLInputElement>>;
export default Combobox;
//# sourceMappingURL=Combobox.d.ts.map