import { Link, useParams } from 'react-router'
import { useApi, type Agent, type Listing } from '../api'
import { date } from '../format'
import { CardGrid } from '../property'
import { Empty, Loading, Problem } from '../ui'

export function AgentsPage() {
  const { data, error, reload } = useApi<Agent[]>('/agent')
  return (
    <>
      <title>Agen | RumahKu</title>
      <h1 className="mb-6 text-3xl">Agen</h1>
      {error ? (
        <Problem error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : data.length === 0 ? (
        <Empty title="Belum ada agen" />
      ) : (
        <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {data.map((a) => (
            <li key={a.id} className="panel">
              <h2 className="text-lg">
                <Link to={`/agen/${encodeURIComponent(a.user.username)}`} className="link">
                  {a.user.full_name}
                </Link>
              </h2>
              {a.agency && <p className="text-sm text-muted">{a.agency.agency_name}</p>}
              {a.bio_description && <p className="mt-3">{a.bio_description}</p>}
            </li>
          ))}
        </ul>
      )}
    </>
  )
}

export function AgentPage() {
  const { username = '' } = useParams()
  const agent = useApi<Agent>(`/agent/${encodeURIComponent(username)}`)
  const a = agent.data
  const listings = useApi<Listing[]>(a ? `/property?agent=${a.id}&limit=50` : null)
  if (agent.error) return <Problem error={agent.error} retry={agent.error.status === 404 ? undefined : agent.reload} />
  if (!a) return <Loading />
  return (
    <>
      <title>{`${a.user.full_name} | RumahKu`}</title>
      <h1 className="text-3xl">{a.user.full_name}</h1>
      <p className="mt-1 text-muted">
        {a.agency && `${a.agency.agency_name}, `}agen sejak {date(a.created_at)}
      </p>
      {a.bio_description && <p className="mt-4 max-w-prose">{a.bio_description}</p>}
      {a.user.phone_number && (
        <a href={`tel:${a.user.phone_number}`} className="btn mt-5">
          Telepon {a.user.phone_number}
        </a>
      )}
      <h2 className="mt-10 mb-4 text-xl">Properti</h2>
      {listings.error ? (
        <Problem error={listings.error} retry={listings.reload} />
      ) : !listings.data ? (
        <Loading />
      ) : listings.data.length === 0 ? (
        <Empty title="Agen ini belum punya properti" />
      ) : (
        <CardGrid items={listings.data} />
      )}
    </>
  )
}
