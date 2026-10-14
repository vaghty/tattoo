"use client";

import * as React from "react";
import * as Primitive from "radix-ui/dialog";
import { X } from "lucide-react";
import { cn } from "@/lib/utils";

export const Dialog = Primitive.Root;
export const DialogTrigger = Primitive.Trigger;
export const DialogTitle = Primitive.Title;
export const DialogDescription = Primitive.Description;
export const DialogClose = Primitive.Close;
export function DialogContent({ className, children, ...props }: React.ComponentProps<typeof Primitive.Content>) {
  return <Primitive.Portal><Primitive.Overlay className="app-dialog-overlay" /><Primitive.Content dir="rtl" className={cn("app-dialog", className)} {...props}><div className="sheet-handle" aria-hidden="true"/>{children}<Primitive.Close className="app-dialog-close"><X size={18}/><span className="sr-only">بستن</span></Primitive.Close></Primitive.Content></Primitive.Portal>;
}
