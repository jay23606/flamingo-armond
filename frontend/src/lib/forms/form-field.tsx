import type { ReactNode } from "react";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { FieldError } from "@/lib/forms/field-error";
import { cn } from "@/lib/utils";

// Optional fields may use `undefined` to mean "unchanged", while the input must stay controlled.
type StringFieldApi = {
  name: string;
  state: { value: string | undefined; meta: { errors: unknown[] } };
  handleBlur: () => void;
  handleChange: (value: string) => void;
};

type BooleanFieldApi = {
  name: string;
  state: { value: boolean; meta: { errors: unknown[] } };
  handleBlur: () => void;
  handleChange: (value: boolean) => void;
};

type CommonProps = {
  label: string;
  backendError?: string;
  // Required when several forms render the same field name on one page.
  idOverride?: string;
  disabled?: boolean;
  placeholder?: string;
  rows?: number;
  testId?: string;
  className?: string;
  autoFocus?: boolean;
  hint?: ReactNode;
  trailing?: ReactNode;
};

type FormFieldProps =
  | (CommonProps & { kind?: "text" | "textarea" | "number"; field: StringFieldApi })
  | (CommonProps & { kind: "checkbox"; field: BooleanFieldApi });

export function FormField(props: FormFieldProps) {
  const {
    label,
    backendError,
    idOverride,
    disabled,
    placeholder,
    rows,
    testId,
    className,
    autoFocus,
    hint,
    trailing,
  } = props;
  const id = idOverride ?? props.field.name;

  if (props.kind === "checkbox") {
    const { field } = props;
    return (
      <div className={cn("flex items-center gap-2", className)}>
        <input
          id={id}
          name={field.name}
          type="checkbox"
          data-testid={testId}
          checked={field.state.value}
          onBlur={field.handleBlur}
          onChange={(e) => field.handleChange(e.target.checked)}
          disabled={disabled}
          className="h-4 w-4 rounded border-input"
        />
        <Label htmlFor={id}>{label}</Label>
      </div>
    );
  }

  const { field, kind } = props;
  const control: ReactNode =
    kind === "textarea" ? (
      <Textarea
        id={id}
        name={field.name}
        data-testid={testId}
        value={field.state.value ?? ""}
        onBlur={field.handleBlur}
        onChange={(e) => field.handleChange(e.target.value)}
        disabled={disabled}
        placeholder={placeholder}
        rows={rows}
        autoFocus={autoFocus}
      />
    ) : (
      <Input
        id={id}
        name={field.name}
        type={kind === "number" ? "number" : undefined}
        data-testid={testId}
        value={field.state.value ?? ""}
        onBlur={field.handleBlur}
        onChange={(e) => field.handleChange(e.target.value)}
        disabled={disabled}
        placeholder={placeholder}
        autoFocus={autoFocus}
      />
    );

  return (
    <div className={cn("space-y-2", className)}>
      <Label htmlFor={id}>{label}</Label>
      {control}
      {hint}
      {trailing}
      <FieldError zodErrors={field.state.meta.errors} backendError={backendError} />
    </div>
  );
}
