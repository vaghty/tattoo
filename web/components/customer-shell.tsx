import { AppShell } from './app-shell';
import { CustomerNav } from './customer-nav';
export function CustomerShell({title,children}:{title:string;children:React.ReactNode}){return <AppShell title={title} customer navigation={<CustomerNav/>}>{children}</AppShell>}
