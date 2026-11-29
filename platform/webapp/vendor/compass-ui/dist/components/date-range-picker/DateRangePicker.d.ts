import { InputHTMLAttributes, ReactNode } from 'react';
export type DateRangePickerMode = 'date' | 'range';
export interface DateRangePickerProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'value' | 'defaultValue' | 'onChange' | 'type' | 'size'> {
    /** Optional CSS class name applied to the root element. */
    className?: string;
    /** Selection mode: single date or range. Default: 'date'. */
    mode?: DateRangePickerMode;
    /** Controlled selected date (single mode). ISO string yyyy-mm-dd. */
    value?: string;
    /** Controlled start date (range mode). ISO string. */
    startDate?: string;
    /** Controlled end date (range mode). ISO string. */
    endDate?: string;
    /** Called when a date is selected (single mode). */
    onChange?: (date: string) => void;
    /** Called when range changes (range mode). */
    onRangeChange?: (start: string, end: string) => void;
    /** Portal mount node for the calendar; defaults to `document.body`. */
    portalContainer?: HTMLElement | null;
    /** Stacking order for the portaled calendar. */
    zIndex?: number;
    /** Trigger text when no date is selected. Default: "mm/dd/yyyy". */
    placeholder?: string;
    /** Formats an ISO `yyyy-mm-dd` date for the trigger. Default: `mm/dd/yyyy`. */
    formatDate?: (iso: string) => string;
    /** Twelve month names, January first. Default: English. */
    monthNames?: string[];
    /** Seven short weekday names, Sunday first. Default: "Su" … "Sa". */
    weekdayNames?: string[];
    /** Accessible name for the calendar dialog. Default: "Date picker". */
    dialogLabel?: string;
    /** Today button text. Default: "Today". */
    todayLabel?: ReactNode;
    /** Accessible name for the previous-month button. Default: "Previous month". */
    previousMonthLabel?: string;
    /** Accessible name for the next-month button. Default: "Next month". */
    nextMonthLabel?: string;
}
/**
 * The Date and Range Picker lets people pick a single date or a start/end range from a
 * calendar. The trigger is a compact field; the calendar is a popover anchored 4px below it.
 */
export default function DateRangePicker({ className, mode, value, startDate, endDate, onChange, onRangeChange, disabled, id: idProp, portalContainer, zIndex, placeholder, formatDate, monthNames, weekdayNames, dialogLabel, todayLabel, previousMonthLabel, nextMonthLabel, }: DateRangePickerProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=DateRangePicker.d.ts.map