import Card from '../../components/common/Card'
import Button from '../../components/common/Button'
import StatusChip from '../../components/common/StatusChip'
import Loader from '../../components/common/Loader'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import Skeleton from '../../components/common/Skeleton'
import ProgressBar from '../../components/campaign/ProgressBar'
import { STATUS_TONES } from '../../../models/constants'
import { formatINR, formatDate } from '../../../utils/format'

const COLOR_TOKENS = [
  ['primary-600', 'bg-primary-600'],
  ['primary-700', 'bg-primary-700'],
  ['primary-50', 'bg-primary-50 border border-neutral-200'],
  ['accent-500', 'bg-accent-500'],
  ['success', 'bg-success'],
  ['info', 'bg-info'],
  ['warning', 'bg-warning'],
  ['danger', 'bg-danger'],
  ['neutral-900', 'bg-neutral-900'],
  ['neutral-700', 'bg-neutral-700'],
  ['neutral-500', 'bg-neutral-500'],
  ['neutral-200', 'bg-neutral-200'],
  ['neutral-50', 'bg-neutral-50 border border-neutral-200'],
]

const ENTITY_TITLES = {
  ngo: 'NGO',
  campaign: 'Campaign',
  donation: 'Donation',
  milestone: 'Milestone',
  allocation: 'Allocation',
  score: 'Transparency score',
}

function Section({ title, children }) {
  return (
    <Card as="section" padding="lg" aria-label={title}>
      <h2 className="text-xl">{title}</h2>
      <div className="mt-4">{children}</div>
    </Card>
  )
}

/**
 * Living style guide: every token and shared component in one place.
 * Reviewers use it to check UI consistency (NFR-U3) before screens are built.
 */
export default function DesignSystemPage() {
  return (
    <div className="space-y-6">
      <header>
        <h1>Design system</h1>
        <p className="mt-2 text-neutral-500">
          Tokens and shared components from <code>docs/design/ui-style-guide.md</code>.
        </p>
      </header>

      <Section title="Colors">
        <ul className="grid grid-cols-2 gap-3 md:grid-cols-4 lg:grid-cols-6">
          {COLOR_TOKENS.map(([name, cls]) => (
            <li key={name}>
              <div className={`h-12 rounded ${cls}`} />
              <p className="mt-1 text-xs text-neutral-700">{name}</p>
            </li>
          ))}
        </ul>
      </Section>

      <Section title="Typography">
        <h1>Heading 1 (30 px)</h1>
        <h2 className="mt-2">Heading 2 (24 px)</h2>
        <h3 className="mt-2">Heading 3 (20 px)</h3>
        <p className="mt-2">Body text (16 px). The quick brown fox jumps over the lazy dog.</p>
        <p className="mt-2 text-sm text-neutral-500">Small text (14 px) for helper text and captions.</p>
        <p className="mt-2 text-xl font-semibold tabular">{formatINR('125000')} · {formatDate('2026-03-05')}</p>
      </Section>

      <Section title="Buttons">
        <div className="flex flex-wrap items-center gap-3">
          <Button>Primary</Button>
          <Button variant="secondary">Secondary</Button>
          <Button variant="danger">Danger</Button>
          <Button variant="ghost">Ghost</Button>
          <Button size="sm">Small</Button>
          <Button loading>Saving</Button>
          <Button disabled>Disabled</Button>
        </div>
      </Section>

      <Section title="Status chips">
        <div className="space-y-3">
          {Object.entries(STATUS_TONES).map(([entity, values]) => (
            <div key={entity} className="flex flex-wrap items-center gap-2">
              <span className="w-40 text-sm font-medium text-neutral-700">{ENTITY_TITLES[entity]}</span>
              {Object.keys(values).map((v) => (
                <StatusChip key={v} entity={entity} value={v} />
              ))}
            </div>
          ))}
        </div>
      </Section>

      <Section title="Progress">
        <div className="max-w-md space-y-4">
          <ProgressBar value={0} label="Empty" />
          <ProgressBar value={62} label="Campaign progress" />
          <ProgressBar value={100} label="Complete" />
        </div>
      </Section>

      <Section title="Feedback states">
        <div className="grid gap-4 md:grid-cols-2">
          <Card><Loader label="Loading campaigns…" /></Card>
          <Card><Skeleton className="mb-2 h-5 w-2/3" /><Skeleton className="h-5 w-full" /></Card>
          <Card><EmptyState title="No donations yet" description="When you donate, your donations appear here." /></Card>
          <ErrorMessage message="We could not load campaigns. Please try again." onRetry={() => {}} />
        </div>
      </Section>
    </div>
  )
}
