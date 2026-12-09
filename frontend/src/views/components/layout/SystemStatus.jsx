import clsx from 'clsx'
import { CheckCircle2, XCircle, Database, Server } from 'lucide-react'
import Card from '../common/Card'
import Skeleton from '../common/Skeleton'
import ErrorMessage from '../common/ErrorMessage'
import { useHealth } from '../../../controllers/useHealth'

function Row({ icon: Icon, label, ok }) {
  return (
    <li className="flex items-center justify-between py-2">
      <span className="flex items-center gap-2 text-neutral-700">
        <Icon className="h-4 w-4" aria-hidden="true" />
        {label}
      </span>
      <span className={clsx('flex items-center gap-1 text-sm font-medium', ok ? 'text-success' : 'text-danger')}>
        {ok ? <CheckCircle2 className="h-4 w-4" aria-hidden="true" /> : <XCircle className="h-4 w-4" aria-hidden="true" />}
        {ok ? 'Running' : 'Unavailable'}
      </span>
    </li>
  )
}

/**
 * SystemStatus: shows the hello-world slice working end to end
 * (React -> Gin -> PostgreSQL). Real data from GET /healthz.
 */
export default function SystemStatus() {
  const { data, isLoading, isError, error, refetch } = useHealth()

  return (
    <Card as="section" aria-labelledby="status-title">
      <h2 id="status-title" className="text-xl">System status</h2>
      <div className="mt-3">
        {isLoading && (
          <div className="space-y-3" aria-label="Checking system status">
            <Skeleton className="h-6 w-full" />
            <Skeleton className="h-6 w-full" />
          </div>
        )}
        {isError && <ErrorMessage message={error?.message} onRetry={refetch} />}
        {data && (
          <>
            <ul className="divide-y divide-neutral-200">
              <Row icon={Server} label="API" ok={data.status === 'ok' || data.status === 'degraded'} />
              <Row icon={Database} label="Database" ok={data.database === 'ok'} />
            </ul>
            <p className="mt-3 text-xs text-neutral-500">Version {data.version}</p>
          </>
        )}
      </div>
    </Card>
  )
}
