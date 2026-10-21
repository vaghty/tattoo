"use client";
import { Dialog as Primitive } from "radix-ui";
import { X } from "lucide-react";
export const Dialog = Primitive.Root;
export function DialogContent({
  title,
  description,
  children,
  closable = true,
}: {
  title: string;
  description: string;
  children: React.ReactNode;
  closable?: boolean;
}) {
  const host =
    typeof document !== "undefined"
      ? document.querySelector<HTMLElement>(".admin-shell")
      : undefined;
  return (
    <Primitive.Portal container={host}>
      <Primitive.Overlay className="dialog-overlay" />
      <Primitive.Content
        className="dialog-content"
        dir="rtl"
        onEscapeKeyDown={(e) => {
          if (!closable) e.preventDefault();
        }}
        onInteractOutside={(e) => {
          if (!closable) e.preventDefault();
        }}
      >
        <Primitive.Title className="text-xl font-bold">{title}</Primitive.Title>
        <Primitive.Description className="mb-6 mt-2 text-sm text-muted-foreground">
          {description}
        </Primitive.Description>
        <Primitive.Close
          className="dialog-close"
          aria-label="بستن"
          disabled={!closable}
        >
          <X size={18} />
        </Primitive.Close>
        {children}
      </Primitive.Content>
    </Primitive.Portal>
  );
}
