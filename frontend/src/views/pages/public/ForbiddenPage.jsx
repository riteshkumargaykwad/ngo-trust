import { Link } from 'react-router-dom'
import { ShieldAlert } from 'lucide-react'
import Button from '../../components/common/Button'
import EmptyState from '../../components/common/EmptyState'

/** Shown when a signed-in user opens a page their role cannot use (HTTP 403 equivalent). */
export default function ForbiddenPage() {
  return (
    <EmptyState
      icon={ShieldAlert}
      title="You do not have access to this page"
      description="Your account does not have the right role for this page. If you think this is a mistake, contact an administrator."
      action={
        <Link to="/">
          <Button variant="primary">Back to home</Button>
        </Link>
      }
    />
  )
}
