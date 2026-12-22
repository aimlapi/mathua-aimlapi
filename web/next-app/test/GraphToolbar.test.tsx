import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import GraphToolbar, { type GraphDomainStat, type GraphSearchConcept } from '../components/GraphToolbar'

const DOMAINS: GraphDomainStat[] = [
  { id: 'arithmetic', total: 40, learned: 20, due: 1, inProgress: 2, pct: 50 },
  { id: 'calc1', total: 50, learned: 10, due: 0, inProgress: 3, pct: 20 },
  { id: 'classical_mechanics', total: 50, learned: 0, due: 0, inProgress: 0, pct: 0 },
]

const CONCEPTS: GraphSearchConcept[] = [
  { id: 'arith.add', label: 'Addition', domain: 'arithmetic' },
  { id: 'calc1.limit', label: 'Limits and Continuity', domain: 'calc1' },
  { id: 'mech.lagrange', label: 'Euler-Lagrange Equation', domain: 'classical_mechanics' },
]

describe('GraphToolbar', () => {
  it('jumps to a matching domain or concept from the unified search input', () => {
    const onSelectDomain = vi.fn()
    const onSelectConcept = vi.fn()
    render(
      <GraphToolbar
        domains={DOMAINS}
        concepts={CONCEPTS}
        conceptStatuses={{ 'calc1.limit': 'learning' }}
        activeDomain={null}
        goalId={null}
        goalLabel={null}
        hasProgress
        theme="dark"
        onSelectDomain={onSelectDomain}
        onSelectConcept={onSelectConcept}
        onOpenGoalPicker={vi.fn()}
      />,
    )

    const input = screen.getByLabelText('Search concepts or domains')
    fireEvent.change(input, { target: { value: 'Calculus' } })
    fireEvent.click(screen.getByRole('option', { name: /^Calculus I/ }))
    expect(onSelectDomain).toHaveBeenCalledWith('calc1')

    fireEvent.change(input, { target: { value: 'Euler' } })
    fireEvent.click(screen.getByRole('option', { name: /Euler-Lagrange Equation/ }))
    expect(onSelectConcept).toHaveBeenCalledWith(CONCEPTS[2])
  })

  it('opens the grouped domain switcher and selects a domain', () => {
    const onSelectDomain = vi.fn()
    render(
      <GraphToolbar
        domains={DOMAINS}
        concepts={CONCEPTS}
        conceptStatuses={{}}
        activeDomain="calc1"
        goalId={null}
        goalLabel={null}
        hasProgress={false}
        theme="dark"
        onSelectDomain={onSelectDomain}
        onSelectConcept={vi.fn()}
        onOpenGoalPicker={vi.fn()}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: /Calculus I/ }))
    expect(screen.getByRole('dialog', { name: 'Choose a domain' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /Classical Mechanics/ }))
    expect(onSelectDomain).toHaveBeenCalledWith('classical_mechanics')
  })

  it('draws no bordered box rounded', () => {
    const { container } = render(
      <GraphToolbar
        domains={DOMAINS}
        concepts={CONCEPTS}
        conceptStatuses={{}}
        activeDomain={null}
        goalId={null}
        goalLabel={null}
        hasProgress
        theme="dark"
        onSelectDomain={vi.fn()}
        onSelectConcept={vi.fn()}
        onOpenGoalPicker={vi.fn()}
      />,
    )

    const offenders = Array.from(container.querySelectorAll<HTMLElement>('*'))
      .map(el => {
        const cls = el.getAttribute('class') ?? ''
        const hasBorder = /\bborder/.test(cls)
        const rounded = /(?:^|\s)rounded-(?!none\b)/.test(cls) || parseFloat(getComputedStyle(el).borderRadius) > 0
        return hasBorder && rounded ? `${el.tagName.toLowerCase()}.${cls}` : null
      })
      .filter((v): v is string => v !== null)

    expect(offenders).toEqual([])
  })
})
