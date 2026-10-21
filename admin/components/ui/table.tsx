import * as React from "react";
import { cn } from "@/lib/utils";
export function Table({ className, ...props }: React.ComponentProps<"table">) {
  return (
    <div className="table-scroll">
      <table
        data-slot="table"
        className={cn("w-full text-sm", className)}
        {...props}
      />
    </div>
  );
}
export function TableHeader(props: React.ComponentProps<"thead">) {
  return (
    <thead
      className="border-b bg-muted/50 text-xs text-muted-foreground"
      {...props}
    />
  );
}
export function TableBody(props: React.ComponentProps<"tbody">) {
  return <tbody className="divide-y divide-border" {...props} />;
}
export function TableRow(props: React.ComponentProps<"tr">) {
  return <tr className="hover:bg-muted/40" {...props} />;
}
export function TableHead(props: React.ComponentProps<"th">) {
  return (
    <th
      className="whitespace-nowrap px-5 py-4 text-start font-medium"
      {...props}
    />
  );
}
export function TableCell(props: React.ComponentProps<"td">) {
  return <td className="px-5 py-4 align-top" {...props} />;
}
