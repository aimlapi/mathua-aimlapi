'use client'

import AdminShell from '@/components/admin/AdminShell'
import SectionHeader from '@/components/SectionHeader'
import AdminLiveInfrastructure from '@/components/admin/live-infrastructure'

export default function AdminInfrastructurePage() {
  return (
    <AdminShell>
      <main className="mx-auto w-full max-w-[1200px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
        <SectionHeader label="Administration" title="Live infrastructure" />
        <p className="mb-6 max-w-3xl font-mono text-xs text-mathua-secondary">
          Read-only provider inventory and status fetched server-side. This page does not change provider resources
          or plans, and it is separate from provider bills and cost estimates on Finance pages.
        </p>
        <AdminLiveInfrastructure />
      </main>
    </AdminShell>
  )
}
