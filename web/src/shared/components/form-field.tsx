import * as React from "react";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from "@/components/ui/field";

interface FormFieldLabelProps extends React.ComponentProps<typeof FieldLabel> {
  required?: boolean;
}

export function FormFieldLabel({
  children,
  required,
  ...props
}: FormFieldLabelProps) {
  return (
    <FieldLabel {...props}>
      {children}
      {required ? (
        <span className="-ml-1 text-destructive" aria-hidden="true">
          *
        </span>
      ) : null}
    </FieldLabel>
  );
}

interface FormFieldProps extends React.ComponentProps<typeof Field> {
  label?: React.ReactNode;
  htmlFor?: string;
  required?: boolean;
  labelClassName?: string;
  description?: React.ReactNode;
  error?: React.ReactNode;
}

export function FormField({
  label,
  htmlFor,
  required,
  labelClassName,
  description,
  error,
  children,
  ...props
}: FormFieldProps) {
  return (
    <Field data-invalid={error ? true : undefined} {...props}>
      {label != null && (
        <FormFieldLabel
          htmlFor={htmlFor}
          required={required}
          className={labelClassName}
        >
          {label}
        </FormFieldLabel>
      )}
      {children}
      {description != null && <FieldDescription>{description}</FieldDescription>}
      {error != null && <FieldError>{error}</FieldError>}
    </Field>
  );
}
