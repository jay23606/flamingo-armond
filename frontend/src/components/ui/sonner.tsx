"use client";

import { CircleCheck, Info, LoaderCircle, OctagonX, TriangleAlert } from "lucide-react";
import { Toaster as Sonner } from "sonner";

type ToasterProps = React.ComponentProps<typeof Sonner>;

// Sonner's [data-sonner-toast][data-styled] selector outranks Tailwind utilities.
const brandToastStyle = {
  "--normal-bg": "var(--brand-primary)",
  "--normal-text": "var(--brand-primary-foreground)",
  "--normal-border": "var(--brand-primary)",
  // Sonner uses gray shades for the close button, which needs contrast against coral.
  "--gray12": "var(--brand-primary-foreground)",
  "--gray4": "color-mix(in oklch, var(--brand-primary-foreground) 35%, transparent)",
  "--gray2": "color-mix(in oklch, var(--brand-primary-foreground) 16%, transparent)",
  "--gray5": "color-mix(in oklch, var(--brand-primary-foreground) 45%, transparent)",
} as React.CSSProperties;

// Following the OS theme would show dark toasts in the light-only UI.
const Toaster = ({ richColors = true, closeButton = true, ...props }: ToasterProps) => {
  return (
    <Sonner
      theme="light"
      richColors={richColors}
      closeButton={closeButton}
      className="toaster group"
      icons={{
        success: <CircleCheck className="h-4 w-4" />,
        info: <Info className="h-4 w-4" />,
        warning: <TriangleAlert className="h-4 w-4" />,
        error: <OctagonX className="h-4 w-4" />,
        loading: <LoaderCircle className="h-4 w-4 animate-spin" />,
      }}
      toastOptions={{
        style: brandToastStyle,
        classNames: {
          toast: "group toast group-[.toaster]:shadow-lg",
          cancelButton: "group-[.toast]:bg-muted group-[.toast]:text-muted-foreground",
        },
      }}
      {...props}
    />
  );
};

export { Toaster };
