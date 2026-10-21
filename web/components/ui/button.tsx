import * as React from "react";
import * as Slot from "radix-ui/slot";
import { cva, type VariantProps } from "class-variance-authority";
import { Loading } from "./loading";
import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex min-h-11 items-center justify-center gap-2 whitespace-nowrap rounded-xl px-5 py-3 text-sm font-bold transition-colors focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring disabled:pointer-events-none disabled:opacity-50 [&_svg]:size-4 [&_svg]:shrink-0",
  { variants: { variant: {
    default: "bg-primary text-primary-foreground hover:bg-primary/90",
    outline: "border border-border bg-background hover:bg-secondary",
    ghost: "hover:bg-secondary",
  }, size: { default: "", sm: "min-h-11 px-3 py-2 text-xs", icon: "size-11 p-0" } }, defaultVariants: { variant: "default", size: "default" } }
);

function Button({ className, variant, size, asChild = false, loading = false, loadingLabel = "در حال ذخیره…", disabled, children, ...props }: React.ComponentProps<"button"> & VariantProps<typeof buttonVariants> & { asChild?: boolean; loading?: boolean; loadingLabel?: string }) {
  const Component = asChild ? Slot.Root : "button";
  return <Component data-slot="button" className={cn(buttonVariants({ variant, size, className }))} disabled={disabled || loading} aria-busy={loading || undefined} aria-label={loading ? loadingLabel : props['aria-label']} {...props}>{asChild ? children : loading ? <><span className="button-label-pending" aria-hidden="true">{children}</span><span className="button-pending"><Loading label={loadingLabel} size="sm" layout="inline" hideLabel/></span></> : children}</Component>;
}
export { Button, buttonVariants };
