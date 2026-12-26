/** Both public and account-specific previews expire against the database
 * snapshot, never the browser wall clock. Counting full request latency is
 * conservative; even a preview with no known boundary is bounded to a minute. */
export function catalogueDeadline(started:number,asOf:string,boundary?:string|null):number {
  return started+Math.min(60_000,boundary?Date.parse(boundary)-Date.parse(asOf):60_000);
}
