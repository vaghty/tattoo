"use client";

import * as React from "react";
import { Dialog as Primitive } from "radix-ui";
import { X } from "lucide-react";
import { cn } from "@/lib/utils";

export const Dialog = Primitive.Root;
export const DialogTrigger = Primitive.Trigger;
export const DialogTitle = Primitive.Title;
export const DialogDescription = Primitive.Description;
export const DialogClose = Primitive.Close;
export function DialogContent({ className, children, ...props }: React.ComponentProps<typeof Primitive.Content>) {
  return <Primitive.Portal><Primitive.Overlay className="fixed inset-0 z-50 bg-foreground/45 backdrop-blur-sm data-[state=open]:animate-in data-[state=open]:fade-in-0" /><Primitive.Content dir="rtl" className={cn("fixed start-1/2 top-1/2 z-50 max-h-[90dvh] w-[calc(100%-2rem)] max-w-lg -translate-y-1/2 translate-x-1/2 overflow-y-auto rounded-3xl border border-border bg-background p-6 shadow-xl focus:outline-none", className)} {...props}>{children}<Primitive.Close className="absolute end-3 top-3 flex size-11 items-center justify-center rounded-full hover:bg-secondary focus-visible:outline-2 focus-visible:outline-primary"><X size={18}/><span className="sr-only">بستن</span></Primitive.Close></Primitive.Content></Primitive.Portal>;
}
