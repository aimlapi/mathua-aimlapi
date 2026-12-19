'use client'

import AdminShell from '@/components/admin/AdminShell'
import SectionHeader from '@/components/SectionHeader'
import AdminOperations from '@/components/admin/operations'

export default function AdminOperationsPage() {
  return (
    <AdminShell>
      <main className="mx-auto w-full max-w-[1200px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
        <SectionHeader label="Administration" title="Operations" />
        <AdminOperations />
      </main>
    </AdminShell>
  )
}
