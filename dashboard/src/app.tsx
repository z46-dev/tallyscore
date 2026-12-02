import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import FileViewer from "@file-viewer/react"
import {
  ArrowDownToLine, ArrowLeft, Check, CheckCircle2,
  CircleAlert, Clock3, ChevronDown, GripVertical, LogOut,
  Moon, MoreHorizontal, RefreshCw, Send, Sun, X,
} from "lucide-react"
import {
  ApiClient, ApiError, fetchCheckHistory, fetchChecks,
  fetchInject, fetchInjects, fetchSubmission, fetchTeamChecks,
  fetchTeams, normalizeApiUrl,
} from "./api"
import type { Check as ScoreCheck, CheckEvent, Inject, QuizQuestion as QuizQuestionType, Submission, Team, User } from "./api"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { DropdownMenu, DropdownMenuContent, DropdownMenuGroup, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Separator } from "@/components/ui/separator"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"

const STORAGE = { url: "tallyscore.apiUrl", token: "tallyscore.token", user: "tallyscore.user", theme: "tallyscore.theme" }
const SCOREBOARD_REFRESH_MS = 15_000
type Session = { url: string; token: string; user: User }
type MainView = "dashboard" | "scoreboards" | "injects"
type ScoreboardFocus = { kind: "history"; teamId: string } | { kind: "teams" }
type InjectWork = { teamId: string; inject: Inject; submission: Submission }
type DashboardRoute = { mainView: MainView; scoreboardFocus: ScoreboardFocus | null; duration: string; injectId: string; injectTeam: string }

function readDashboardRoute(): DashboardRoute {
  const segments = window.location.pathname.split("/").filter(Boolean).map(segment => {
    try { return decodeURIComponent(segment) } catch { return segment }
  })
  const duration = new URLSearchParams(window.location.search).get("duration")
  const validDuration = ["30m", "1h", "6h", "24h"].includes(duration ?? "") ? duration! : "30m"
  if (segments[0] === "scoreboards" && segments[1] === "teams") {
    return { mainView: "scoreboards", scoreboardFocus: segments[2] ? { kind: "history", teamId: segments[2] } : { kind: "teams" }, duration: validDuration, injectId: "", injectTeam: "" }
  }
  if (segments[0] === "scoreboards") return { mainView: "scoreboards", scoreboardFocus: null, duration: validDuration, injectId: "", injectTeam: "" }
  if (segments[0] === "injects") return { mainView: "injects", scoreboardFocus: null, duration: validDuration, injectTeam: segments[1] ?? "", injectId: segments[2] ?? "" }
  return { mainView: "dashboard", scoreboardFocus: null, duration: validDuration, injectId: "", injectTeam: "" }
}

function dashboardRoutePath(mainView: MainView, focus: ScoreboardFocus | null, duration: string, teamId: string, injectId: string) {
  if (mainView === "scoreboards" && focus?.kind === "teams") return "/scoreboards/teams"
  if (mainView === "scoreboards" && focus?.kind === "history") return `/scoreboards/teams/${encodeURIComponent(focus.teamId)}${duration === "30m" ? "" : `?duration=${encodeURIComponent(duration)}`}`
  if (mainView === "injects" && teamId && injectId) return `/injects/${encodeURIComponent(teamId)}/${encodeURIComponent(injectId)}`
  return `/${mainView}`
}

function readTheme(): "light" | "dark" {
  return localStorage.getItem(STORAGE.theme) === "dark" ? "dark" : "light"
}

function readSession(): Session | null {
  try {
    const url = localStorage.getItem(STORAGE.url)
    const token = localStorage.getItem(STORAGE.token)
    const user = localStorage.getItem(STORAGE.user)
    const savedUser = user ? JSON.parse(user) as User : null
    return url && savedUser ? { url, token: token ?? "", user: savedUser } : null
  } catch { return null }
}

function App() {
  const [initialRoute] = useState(readDashboardRoute)
  const [theme, setTheme] = useState(readTheme)
  const [session, setSession] = useState<Session | null>(readSession)
  const [apiUrl, setApiUrl] = useState(() => localStorage.getItem(STORAGE.url) ?? "")
  const [teams, setTeams] = useState<Team[]>([])
  const [activeTeam, setActiveTeam] = useState("")
  const [teamScoped, setTeamScoped] = useState(false)
  const [mainView, setMainView] = useState<MainView>(initialRoute.mainView)
  const [scoreboardFocus, setScoreboardFocus] = useState<ScoreboardFocus | null>(initialRoute.scoreboardFocus)
  const [pageDirection, setPageDirection] = useState<"left" | "right">("right")
  const [checks, setChecks] = useState<ScoreCheck[]>([])
  const [allTeamChecks, setAllTeamChecks] = useState<Record<string, ScoreCheck[]>>({})
  const [events, setEvents] = useState<CheckEvent[]>([])
  const [injectWork, setInjectWork] = useState<InjectWork[]>([])
  const [injectLoading, setInjectLoading] = useState(false)
  const [injectError, setInjectError] = useState("")
  const [selectedInject, setSelectedInject] = useState(initialRoute.injectId)
  const [selectedInjectTeam, setSelectedInjectTeam] = useState(initialRoute.injectTeam)
  const loadedInject = useRef("")
  const [selectedDefinition, setSelectedDefinition] = useState<Inject | null>(null)
  const [submission, setSubmission] = useState<Submission | null>(null)
  const [duration, setDuration] = useState(initialRoute.duration)
  const [focusedChecks, setFocusedChecks] = useState<ScoreCheck[]>([])
  const [focusedEvents, setFocusedEvents] = useState<CheckEvent[]>([])
  const [focusedLoading, setFocusedLoading] = useState(false)
  const [error, setError] = useState("")
  const [loading, setLoading] = useState(false)
  const [connecting, setConnecting] = useState(false)
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [connectMessage, setConnectMessage] = useState("")

  const api = useMemo(() => session ? new ApiClient(session.url, session.token) : null, [session])
  const visibleTeams = useMemo(() => session?.user.username === "Anonymous" || session?.user.grader
    ? teams
    : teams.filter(team => session?.user.teams.includes(team.id)), [session?.user, teams])

  useEffect(() => {
    const restoreRoute = () => {
      const route = readDashboardRoute()
      const nextView = session?.user.username === "Anonymous" && route.mainView === "injects" ? "dashboard" : route.mainView
      setMainView(nextView)
      setScoreboardFocus(route.scoreboardFocus)
      setDuration(route.duration)
      if (route.injectId !== selectedInject || route.injectTeam !== selectedInjectTeam) {
        setSelectedDefinition(null)
        setSubmission(null)
      }
      setSelectedInject(route.injectId)
      setSelectedInjectTeam(route.injectTeam)
      if (route.injectTeam) setActiveTeam(route.injectTeam)
    }
    window.addEventListener("popstate", restoreRoute)
    return () => window.removeEventListener("popstate", restoreRoute)
  }, [session?.user.username, selectedInject, selectedInjectTeam])

  useEffect(() => {
    const route = dashboardRoutePath(mainView, scoreboardFocus, duration, selectedInjectTeam, selectedInject)
    const current = `${window.location.pathname}${window.location.search}`
    if (current !== route) window.history.pushState(null, "", route)
  }, [mainView, scoreboardFocus, duration, selectedInjectTeam, selectedInject])

  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark")
    localStorage.setItem(STORAGE.theme, theme)
  }, [theme])

  useEffect(() => {
    if (!session) return
    let canceled = false
    if (session.user.username === "Anonymous") return
    const client = new ApiClient(session.url, session.token)
    client.request<User>("/auth/me").then(user => {
      if (canceled) return
      const next = { ...session, user }
      localStorage.setItem(STORAGE.user, JSON.stringify(user))
      setSession(next)
    }).catch(reason => {
      if (canceled) return
      if (!(reason instanceof ApiError) || reason.status !== 401) return
      localStorage.removeItem(STORAGE.token)
      localStorage.removeItem(STORAGE.user)
      setSession(null)
      setApiUrl(session.url)
      setConnectMessage("Your saved session expired. Connect to the engine again.")
    })
    return () => { canceled = true }
    // The saved session is deliberately validated once at app startup.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const refreshWorkspace = useCallback(async () => {
    if (!api) return
    setLoading(true)
    setError("")
    try {
      const loadedTeams = await fetchTeams(api)
      setTeams(loadedTeams)
      const availableTeams = session?.user.username === "Anonymous" || session?.user.grader
        ? loadedTeams
        : loadedTeams.filter(team => session?.user.teams.includes(team.id))
      const preferred = availableTeams[0]?.id ?? ""
      setActiveTeam(current => availableTeams.some(team => team.id === current) ? current : preferred)
      const isTeamScoped = !!preferred
      setTeamScoped(isTeamScoped)
      if (isTeamScoped) {
        const teamChecks = await fetchTeamChecks(api, preferred)
        setChecks(teamChecks)
      } else {
        const loadedChecks = await fetchChecks(api)
        setChecks(loadedChecks)
      }
    } catch (e) { setError(e instanceof Error ? e.message : "Could not load engine data") }
    finally { setLoading(false) }
  }, [api, session?.user.teams])

  useEffect(() => { void refreshWorkspace() }, [refreshWorkspace])

  useEffect(() => {
    if (!api || !teams.length) { setAllTeamChecks({}); return }
    let canceled = false
    const refreshTeamChecks = async () => {
      try {
        const rows = await Promise.all(teams.map(async team => [team.id, await fetchTeamChecks(api, team.id)] as const))
        if (!canceled) setAllTeamChecks(Object.fromEntries(rows))
      } catch (e) {
        if (!canceled) setError(e instanceof Error ? e.message : "Could not load team scoreboards")
      }
    }
    void refreshTeamChecks()
    const interval = window.setInterval(() => void refreshTeamChecks(), SCOREBOARD_REFRESH_MS)
    return () => { canceled = true; window.clearInterval(interval) }
  }, [api, teams])

  useEffect(() => {
    if (!api || !activeTeam) { setEvents([]); return }
    if (!teamScoped) {
      setEvents([])
      return
    }
    let canceled = false
    const refreshTeamHistory = async () => {
      try {
        const [teamChecks, history] = await Promise.all([fetchTeamChecks(api, activeTeam), fetchCheckHistory(api, activeTeam, duration)])
        if (canceled) return
        setChecks(teamChecks)
        setEvents(history)
      } catch (e) {
        if (!canceled) setError(e instanceof Error ? e.message : "Could not load team data")
      }
    }
    void refreshTeamHistory()
    const interval = window.setInterval(() => void refreshTeamHistory(), SCOREBOARD_REFRESH_MS)
    return () => { canceled = true; window.clearInterval(interval) }
  }, [api, activeTeam, duration, session?.user.username, teamScoped])

  useEffect(() => {
    if (!api || !session || session.user.username === "Anonymous" || !visibleTeams.length) {
      setInjectWork([])
      setInjectError("")
      return
    }
    let canceled = false
    setInjectLoading(true)
    setInjectError("")
    Promise.all(visibleTeams.map(async team => {
      const assigned = await fetchInjects(api, team.id)
      return Promise.all(assigned.map(async inject => ({
        teamId: team.id,
        inject,
        submission: await fetchSubmission(api, team.id, inject.id).catch(() => ({ submitted: false } as Submission))
      })))
    })).then(rows => { if (!canceled) setInjectWork(rows.flat()) })
      .catch(e => { if (!canceled) setInjectError(e instanceof Error ? e.message : "Could not load injects") })
      .finally(() => { if (!canceled) setInjectLoading(false) })
    return () => { canceled = true }
  }, [api, session, visibleTeams])

  useEffect(() => {
    if (!api || mainView !== "scoreboards" || !scoreboardFocus || scoreboardFocus.kind !== "history") {
      setFocusedChecks([])
      setFocusedEvents([])
      return
    }
    let canceled = false
    setFocusedLoading(true)
    const refreshFocusedHistory = async () => {
      try {
        const [loadedChecks, loadedEvents] = await Promise.all([
          fetchTeamChecks(api, scoreboardFocus.teamId),
          fetchCheckHistory(api, scoreboardFocus.teamId, duration)
        ])
        if (!canceled) { setFocusedChecks(loadedChecks); setFocusedEvents(loadedEvents) }
      } catch (e) {
        if (!canceled) setError(e instanceof Error ? e.message : "Could not load scoreboard")
      } finally {
        if (!canceled) setFocusedLoading(false)
      }
    }
    void refreshFocusedHistory()
    const interval = window.setInterval(() => void refreshFocusedHistory(), SCOREBOARD_REFRESH_MS)
    return () => { canceled = true; window.clearInterval(interval) }
  }, [api, mainView, scoreboardFocus, duration])

  const connect = async (withLogin: boolean) => {
    setConnecting(true); setError(""); setConnectMessage("")
    try {
      const url = normalizeApiUrl(apiUrl)
      const publicClient = new ApiClient(url)
      await publicClient.request<{ ok: boolean }>("/health")
      if (!withLogin) {
        localStorage.setItem(STORAGE.url, url)
        localStorage.removeItem(STORAGE.token)
        const anonymous = { url, token: "", user: { username: "Anonymous", full_name: "Anonymous access", grader: false, teams: [] } }
        localStorage.setItem(STORAGE.user, JSON.stringify(anonymous.user))
        setMainView("dashboard"); setScoreboardFocus(null); setSelectedInject(""); setSelectedInjectTeam("")
        setApiUrl(url); setSession(anonymous)
        return
      }
      if (!username.trim() || !password) throw new Error("Enter both username and password to sign in.")
      const login = await publicClient.request<{ token: string; user: User }>("/auth/login", { method: "POST", body: JSON.stringify({ username, password }) })
      const next = { url, token: login.token, user: login.user }
      localStorage.setItem(STORAGE.url, url); localStorage.setItem(STORAGE.token, login.token); localStorage.setItem(STORAGE.user, JSON.stringify(login.user))
      setApiUrl(url); setSession(next); setPassword("")
    } catch (e) { setError(e instanceof Error ? e.message : "Could not connect") }
    finally { setConnecting(false) }
  }

  const signOut = () => {
    localStorage.removeItem(STORAGE.token); localStorage.removeItem(STORAGE.user)
    setApiUrl(""); setSession(null); setTeams([]); setChecks([]); setEvents([]); setInjectWork([])
    setActiveTeam(""); setSelectedInject(""); setSelectedInjectTeam(""); loadedInject.current = ""; setSelectedDefinition(null); setSubmission(null); setMainView("dashboard"); setScoreboardFocus(null); setError("")
  }

  const switchAccount = () => {
    const currentUrl = session?.url ?? ""
    signOut()
    localStorage.setItem(STORAGE.url, currentUrl)
    setApiUrl(currentUrl)
  }

  const selectInject = async (id: string, teamId = activeTeam) => {
    if (!api || !teamId) return
    loadedInject.current = `${teamId}/${id}`
    setActiveTeam(teamId)
    setSelectedInject(id); setSelectedInjectTeam(teamId); setSelectedDefinition(null); setSubmission(null); setError("")
    try {
      const [definition, currentSubmission] = await Promise.all([fetchInject(api, teamId, id), fetchSubmission(api, teamId, id)])
      setSelectedDefinition(definition); setSubmission(currentSubmission)
    } catch (e) { setError(e instanceof Error ? e.message : "Could not load inject") }
  }

  useEffect(() => {
    if (!api || mainView !== "injects" || !selectedInject || !selectedInjectTeam) return
    const key = `${selectedInjectTeam}/${selectedInject}`
    if (loadedInject.current === key) return
    void selectInject(selectedInject, selectedInjectTeam)
  }, [api, mainView, selectedInject, selectedInjectTeam])

  if (!session) return <ConnectScreen url={apiUrl} setUrl={setApiUrl} username={username} setUsername={setUsername} password={password} setPassword={setPassword} error={error} message={connectMessage} pending={connecting} onContinue={() => void connect(Boolean(username.trim() || password))} theme={theme} setTheme={setTheme} />

  const canViewInjects = session.user.username !== "Anonymous"
  const isGrader = session.user.grader
  const isAnonymous = session.user.username === "Anonymous"
    const assignedInjectWork = injectWork.filter(work => visibleTeams.some(team => team.id === work.teamId))
  const viewOrder: MainView[] = ["dashboard", "scoreboards", "injects"]
  const navigate = (next: MainView) => {
    setPageDirection(viewOrder.indexOf(next) >= viewOrder.indexOf(mainView) ? "right" : "left")
    setMainView(next)
    if (next === "scoreboards") setScoreboardFocus(null)
  }
  const openScoreboard = (focus: ScoreboardFocus) => {
    setPageDirection("right")
    setMainView("scoreboards")
    setScoreboardFocus(focus)
    if (focus.kind === "history") setDuration("30m")
  }
  const backToScoreboards = () => {
    setPageDirection("left")
    setScoreboardFocus(null)
  }
  const screenKey = `${mainView}-${scoreboardFocus?.kind ?? "hub"}-${scoreboardFocus?.kind === "history" ? scoreboardFocus.teamId : ""}`

  return (
    <div className="theme-motion flex h-dvh flex-col overflow-hidden bg-background text-foreground">
      <header className="z-30 shrink-0 border-b bg-background">
        <div className="grid h-16 w-full grid-cols-[1fr_auto_1fr] items-center gap-4 px-4 sm:px-7">
          <div className="flex items-center gap-3"><div className="font-semibold tracking-tight">tallyscore</div>{!isGrader && !isAnonymous && visibleTeams.length > 1 && <Select value={activeTeam} onValueChange={value => value && setActiveTeam(value)}><SelectTrigger className="max-w-44"><SelectValue placeholder="Team" /></SelectTrigger><SelectContent><SelectGroup>{visibleTeams.map(team => <SelectItem key={team.id} value={team.id}>{team.name || team.id}</SelectItem>)}</SelectGroup></SelectContent></Select>}</div>
          {!(mainView === "scoreboards" && scoreboardFocus) ? <nav aria-label="Main views" className="flex items-center gap-1">
            <Button size="sm" variant={mainView === "dashboard" ? "secondary" : "ghost"} className="rounded-full" aria-current={mainView === "dashboard" ? "page" : undefined} onClick={() => navigate("dashboard")}>Dashboard</Button>
            <Button size="sm" variant={mainView === "scoreboards" ? "secondary" : "ghost"} className="rounded-full" aria-current={mainView === "scoreboards" ? "page" : undefined} onClick={() => navigate("scoreboards")}>Scoreboards</Button>
            {canViewInjects && <Button size="sm" variant={mainView === "injects" ? "secondary" : "ghost"} className="rounded-full" aria-current={mainView === "injects" ? "page" : undefined} onClick={() => navigate("injects")}>Injects</Button>}
          </nav> : <div />}
          <div className="flex items-center justify-end gap-2">
            <Button variant="ghost" size="icon" aria-label="Refresh data" onClick={() => void refreshWorkspace()} disabled={loading}><RefreshCw className={loading ? "animate-spin" : ""} /></Button>
            <DropdownMenu>
              <DropdownMenuTrigger render={<Button variant="outline" size="icon" aria-label="Open account menu"><MoreHorizontal /></Button>} />
              <DropdownMenuContent align="end" className="w-64">
                <DropdownMenuGroup><DropdownMenuLabel>{session.user.full_name || session.user.username}<div className="mt-0.5 font-normal text-muted-foreground">{session.user.grader ? "Grader" : session.user.username === "Anonymous" ? "Anonymous access" : "Team member"}</div></DropdownMenuLabel></DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuGroup><div className="flex items-center justify-between px-2 py-2 text-sm"><span className="flex items-center gap-2">{theme === "dark" ? <Moon /> : <Sun />} Appearance</span><Switch checked={theme === "dark"} onCheckedChange={checked => setTheme(checked ? "dark" : "light")} aria-label="Toggle dark theme" /></div></DropdownMenuGroup>
                {session.user.username === "Anonymous" && <><DropdownMenuSeparator /><DropdownMenuGroup><DropdownMenuItem onClick={switchAccount}><LogOut data-icon="inline-start" />Sign in</DropdownMenuItem></DropdownMenuGroup></>}
                <DropdownMenuSeparator />
                <DropdownMenuGroup><DropdownMenuItem onClick={signOut}><LogOut data-icon="inline-start" />Clear connection and sign out</DropdownMenuItem></DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
      </header>

      <main className={`min-h-0 flex-1 overscroll-contain [scrollbar-color:var(--muted-foreground)_transparent] [scrollbar-width:thin] ${mainView === "injects" ? "overflow-hidden" : "overflow-y-auto"}`}>
        <div key={screenKey} className={`page-enter-${pageDirection} mx-auto max-w-[1440px] px-4 sm:px-7 ${mainView === "injects" ? "h-full min-h-0 py-3" : "min-h-full py-6"}`}>
          {error && <Alert variant="destructive" className="mb-5"><CircleAlert /><AlertTitle>Could not load data</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}
          {mainView === "dashboard" && <DashboardView teams={visibleTeams} allTeams={teams} checks={checks} events={events} allTeamChecks={allTeamChecks} injectWork={assignedInjectWork} activeTeam={activeTeam} grader={isGrader} anonymous={isAnonymous} loading={loading} onScoreboard={openScoreboard} onInject={(id, teamId) => { void selectInject(id, teamId); navigate("injects") }} />}
          {mainView === "scoreboards" && <ScoreboardsView teams={teams} focus={scoreboardFocus} checks={focusedChecks} events={focusedEvents} allTeamChecks={allTeamChecks} duration={duration} setDuration={setDuration} loading={focusedLoading} onFocus={openScoreboard} onBack={backToScoreboards} />}
          {mainView === "injects" && canViewInjects && <InjectsView work={assignedInjectWork} selectedId={selectedInject} selectedTeam={selectedInjectTeam} definition={selectedDefinition} submission={submission} loading={injectLoading} error={injectError} onSelect={(id, teamId) => void selectInject(id, teamId)} api={api!} grader={isGrader} theme={theme} reload={() => { void selectInject(selectedInject, selectedInjectTeam); void Promise.all(assignedInjectWork.map(async item => ({ ...item, submission: await fetchSubmission(api!, item.teamId, item.inject.id).catch(() => ({ submitted: false } as Submission)) }))).then(setInjectWork) }} />}
        </div>
      </main>
    </div>
  )
}

function ConnectScreen(props: { url: string; setUrl: (v: string) => void; username: string; setUsername: (v: string) => void; password: string; setPassword: (v: string) => void; error: string; message: string; pending: boolean; onContinue: () => void; theme: string; setTheme: (v: "light" | "dark") => void }) {
  return <div className="theme-motion min-h-screen bg-background text-foreground">
    <header className="flex h-14 items-center justify-between border-b px-5 sm:px-8"><span className="font-semibold tracking-tight">tallyscore <span className="font-normal text-muted-foreground">dashboard</span></span><Button variant="ghost" size="icon" aria-label="Toggle theme" onClick={() => props.setTheme(props.theme === "dark" ? "light" : "dark")}>{props.theme === "dark" ? <Sun /> : <Moon />}</Button></header>
    <main className="mx-auto flex min-h-[calc(100vh-3.5rem)] max-w-md items-center px-5 py-10">
      <Card className="w-full rounded-md"><CardHeader className="pb-2"><CardTitle className="text-xl">Connect to an engine</CardTitle></CardHeader><CardContent><FieldGroup>
        <Field><FieldLabel htmlFor="engine-url">Engine API URL</FieldLabel><Input id="engine-url" placeholder="https://engine.example.com" value={props.url} onChange={e => props.setUrl(e.target.value)} autoComplete="url" /></Field>
        <Separator />
        <details className="group rounded-md border px-3 py-2">
          <summary className="flex cursor-pointer list-none items-center justify-between text-sm font-medium [&::-webkit-details-marker]:hidden">Credentials <ChevronDown className="size-4 text-muted-foreground transition-transform group-open:rotate-180" /></summary>
          <FieldGroup className="mt-4 gap-3"><Field><FieldLabel htmlFor="username">Username</FieldLabel><Input id="username" value={props.username} onChange={e => props.setUsername(e.target.value)} autoComplete="username" /></Field><Field><FieldLabel htmlFor="password">Password</FieldLabel><Input id="password" type="password" value={props.password} onChange={e => props.setPassword(e.target.value)} autoComplete="current-password" /></Field></FieldGroup>
        </details>
      </FieldGroup>
      {props.error && <Alert variant="destructive" className="mt-5"><CircleAlert /><AlertDescription>{props.error}</AlertDescription></Alert>}
      {props.message && <Alert className="mt-5"><CheckCircle2 /><AlertDescription>{props.message}</AlertDescription></Alert>}
      <div className="mt-6"><Button className="w-full rounded-md" onClick={props.onContinue} disabled={props.pending || !props.url.trim()}>{props.pending ? "Connectingâ€¦" : "Continue"}</Button></div></CardContent></Card>
    </main>
  </div>
}

function DashboardView({ teams, allTeams, checks, events, allTeamChecks, injectWork, activeTeam, grader, anonymous, loading, onScoreboard, onInject }: { teams: Team[]; allTeams: Team[]; checks: ScoreCheck[]; events: CheckEvent[]; allTeamChecks: Record<string, ScoreCheck[]>; injectWork: InjectWork[]; activeTeam: string; grader: boolean; anonymous: boolean; loading: boolean; onScoreboard: (focus: ScoreboardFocus) => void; onInject: (id: string, teamId: string) => void }) {
  const leaderboard = [...allTeams].sort((a, b) => (b.score ?? 0) - (a.score ?? 0))
  const teamWork = injectWork.filter(item => item.teamId === activeTeam && !item.inject.external_grading)
  const needsGrading = injectWork.filter(item => item.inject.external_grading ? !item.submission.graded || !item.submission.published : item.submission.submitted && (!item.submission.graded || !item.submission.published))
  const urgent = teamWork.filter(item => !item.submission.submitted && item.inject.available).sort((a, b) => (a.inject.availability?.due ? Date.parse(a.inject.availability.due) : Infinity) - (b.inject.availability?.due ? Date.parse(b.inject.availability.due) : Infinity)).slice(0, 3)
  const alerts = checks.filter(check => check.latest_result && !isGood(check.latest_result.state))
  return <div className="grid gap-4 lg:grid-cols-2">
    <Card className="lg:col-span-2"><CardHeader className="pb-2"><CardTitle>Leaderboard</CardTitle></CardHeader><CardContent><div className="divide-y">{leaderboard.map((team, index) => { const teamChecks = allTeamChecks[team.id] ?? []; const up = teamChecks.filter(check => check.latest_result && isGood(check.latest_result.state)).length; return <div key={team.id} className="grid grid-cols-[2rem_1fr_auto_auto] items-center gap-3 py-2.5"><span className="font-mono text-sm text-muted-foreground">{index + 1}</span><span className="truncate font-medium">{team.name || team.id}</span><span className="text-xs text-muted-foreground sm:text-sm">{up}/{teamChecks.length} checks up</span><span className="min-w-16 text-right font-mono">{(team.score ?? 0).toLocaleString()} pts</span></div> })}{!leaderboard.length && <p className="py-5 text-sm text-muted-foreground">{loading ? "Loading teams..." : "No teams"}</p>}</div></CardContent></Card>
    {!anonymous && !grader && <>
      <Card><CardHeader className="pb-2"><CardTitle>Checks needing attention</CardTitle></CardHeader><CardContent>{alerts.length ? <div className="divide-y">{alerts.map(check => <div key={check.id} className="flex items-center gap-3 py-2.5"><StateDot state={check.latest_result!.state} /><span className="min-w-0 flex-1 truncate">{check.name || check.id}</span><Badge variant={stateVariant(check.latest_result!.state)}>{check.latest_result!.state}</Badge></div>)}</div> : <p className="py-2 text-sm text-muted-foreground">All checks are okay.</p>}</CardContent></Card>
      <Card><CardHeader className="pb-2"><CardTitle>Injects to do</CardTitle></CardHeader><CardContent>{urgent.length ? <div className="divide-y">{urgent.map(item => <button key={`${item.teamId}-${item.inject.id}`} onClick={() => onInject(item.inject.id, item.teamId)} className="flex w-full items-center justify-between gap-3 py-2.5 text-left hover:text-primary"><span className="truncate">{item.inject.name}</span><span className="shrink-0 text-xs text-muted-foreground">{item.inject.availability?.due ? `Due ${new Date(item.inject.availability.due).toLocaleDateString()}` : "Open"}</span></button>)}</div> : <p className="py-2 text-sm text-muted-foreground">No injects to do.</p>}</CardContent></Card>
      <Card className="lg:col-span-2"><CardHeader className="pb-2"><CardTitle>Last 30 minutes</CardTitle></CardHeader><CardContent><button className="block w-full text-left" onClick={() => onScoreboard({ kind: "history", teamId: activeTeam })} aria-label="Open team scoreboard"><ScoreboardGrid checks={checks} events={events} teams={[]} allTeamChecks={{}} mode="history" duration="30m" compact loading={loading} /></button></CardContent></Card>
    </>}
    {(anonymous || grader) && <Card className="lg:col-span-2"><CardHeader className="pb-2"><CardTitle>Teams now</CardTitle></CardHeader><CardContent><button className="block w-full text-left" onClick={() => onScoreboard({ kind: "teams" })} aria-label="Open all teams scoreboard"><ScoreboardGrid checks={[]} events={[]} teams={teams} allTeamChecks={allTeamChecks} mode="teams" duration="30m" compact loading={loading || (teams.length > 0 && Object.keys(allTeamChecks).length < teams.length)} /></button></CardContent></Card>}
    {grader && <Card className="lg:col-span-2"><CardHeader className="pb-2"><CardTitle>Injects to grade</CardTitle></CardHeader><CardContent>{needsGrading.length ? <div className="divide-y">{needsGrading.slice(0, 6).map(item => <button key={`${item.teamId}-${item.inject.id}`} onClick={() => onInject(item.inject.id, item.teamId)} className="flex w-full items-center justify-between gap-3 py-2.5 text-left hover:text-primary"><span className="truncate">{item.inject.name}</span><span className="shrink-0 text-xs text-muted-foreground">{allTeams.find(team => team.id === item.teamId)?.name || item.teamId}</span></button>)}</div> : <p className="py-2 text-sm text-muted-foreground">Nothing waiting for grading.</p>}</CardContent></Card>}
  </div>
}

function ScoreboardsView({ teams, focus, checks, events, allTeamChecks, duration, setDuration, loading, onFocus, onBack }: { teams: Team[]; focus: ScoreboardFocus | null; checks: ScoreCheck[]; events: CheckEvent[]; allTeamChecks: Record<string, ScoreCheck[]>; duration: string; setDuration: (s: string) => void; loading: boolean; onFocus: (focus: ScoreboardFocus) => void; onBack: () => void }) {
  if (!focus) return <div><h1 className="mb-4 text-2xl font-semibold tracking-tight">Scoreboards</h1><div className="divide-y border-y"><button onClick={() => onFocus({ kind: "teams" })} className="flex w-full items-center justify-between py-4 text-left hover:text-primary"><span className="font-medium">All teams now</span><span className="text-sm text-muted-foreground">Teams by checks</span></button>{teams.map(team => <button key={team.id} onClick={() => onFocus({ kind: "history", teamId: team.id })} className="flex w-full items-center justify-between py-4 text-left hover:text-primary"><span className="font-medium">{team.name || team.id}</span><span className="text-sm text-muted-foreground">Historical</span></button>)}</div></div>
  return <div className="flex min-h-0 flex-col gap-4"><div className="flex items-center justify-between gap-3"><div className="flex items-center gap-3"><Button variant="ghost" size="icon" aria-label="Back to scoreboards" onClick={onBack}><ArrowLeft /></Button><div><h1 className="text-xl font-semibold">{focus.kind === "teams" ? "All teams now" : teams.find(team => team.id === focus.teamId)?.name || focus.teamId}</h1><p className="text-sm text-muted-foreground">{focus.kind === "teams" ? "Current state by team" : "Check history"}</p></div></div>{focus.kind === "history" && <Select value={duration} onValueChange={value => value && setDuration(value)}><SelectTrigger className="w-36"><SelectValue /></SelectTrigger><SelectContent><SelectGroup><SelectItem value="30m">Last 30 minutes</SelectItem><SelectItem value="1h">Last hour</SelectItem><SelectItem value="6h">Last 6 hours</SelectItem><SelectItem value="24h">Last 24 hours</SelectItem></SelectGroup></SelectContent></Select>}</div><ScoreboardGrid checks={checks} events={events} teams={teams} allTeamChecks={allTeamChecks} mode={focus.kind} duration={duration} compact={false} loading={loading || (focus.kind === "teams" && teams.length > 0 && Object.keys(allTeamChecks).length < teams.length)} /></div>
}

function ScoreboardGrid({ checks, events, teams, allTeamChecks, mode, duration, compact, loading }: { checks: ScoreCheck[]; events: CheckEvent[]; teams: Team[]; allTeamChecks: Record<string, ScoreCheck[]>; mode: "history" | "teams"; duration: string; compact: boolean; loading: boolean }) {
  const [now, setNow] = useState(Date.now)
  const gridViewport = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (mode !== "history") return
    const interval = window.setInterval(() => setNow(Date.now()), SCOREBOARD_REFRESH_MS)
    return () => window.clearInterval(interval)
  }, [mode])
  const buckets = useMemo(() => { const span = durationMilliseconds(duration); const start = now - span; return Array.from({ length: compact ? 6 : 12 }, (_, index) => new Date(start + span * (index + 1) / (compact ? 6 : 12))) }, [duration, compact, now])
  useEffect(() => {
    if (mode === "history" && gridViewport.current) gridViewport.current.scrollLeft = gridViewport.current.scrollWidth
  }, [mode, events, buckets])
  const historyRows = checks.map(check => ({ id: check.id, name: check.name, cells: buckets.map(bucket => events.filter(event => event.check_id === check.id && new Date(event.timestamp) <= bucket).sort((a, b) => Date.parse(b.timestamp) - Date.parse(a.timestamp))[0] ?? null) }))
  const keys = new Map<string, string>()
  const byTeam = new Map<string, Map<string, ScoreCheck>>()
  teams.forEach(team => { const map = new Map<string, ScoreCheck>(); (allTeamChecks[team.id] ?? []).forEach(check => { const key = check.id.startsWith(`${team.id}/`) ? check.id.slice(team.id.length + 1) : check.id; map.set(key, check); if (!keys.has(key)) keys.set(key, check.name || key) }); byTeam.set(team.id, map) })
  const rows = mode === "history" ? historyRows : [...keys].map(([id, name]) => ({ id, name, cells: teams.map(team => byTeam.get(team.id)?.get(id)?.latest_result ?? null) }))
  if (loading) return <Skeleton className={compact ? "h-24 w-full" : "h-56 w-full"} />
  if (!rows.length) return <p className="py-5 text-sm text-muted-foreground">No check data available.</p>
  return <div ref={gridViewport} tabIndex={0} aria-label={mode === "history" ? "Historical check scoreboard" : "Current team check scoreboard"} className={`overflow-auto border ${compact ? "max-h-40" : "max-h-[calc(100dvh-190px)]"}`}><table className="w-full border-collapse text-left text-xs"><thead className="sticky top-0 z-10 bg-muted"><tr><th className={`sticky left-0 z-20 border-b border-r bg-muted px-2 text-left ${compact ? "min-w-32 py-1" : "min-w-52 py-2"}`}>Check</th>{(mode === "history" ? buckets : teams).map(column => <th key={mode === "history" ? (column as Date).toISOString() : (column as Team).id} className="border-b border-r px-1 text-center font-medium">{mode === "history" ? historyColumnLabel(column as Date) : (column as Team).name || (column as Team).id}</th>)}</tr></thead><tbody>{rows.map(row => <tr key={row.id}><th className={`sticky left-0 z-[1] border-b border-r bg-background px-2 text-left font-medium ${compact ? "py-1" : "py-2"}`}>{row.name || row.id.split("/").at(-1)}</th>{row.cells.map((cell, index) => <td key={`${row.id}-${index}`} className="border-b border-r p-0"><ScoreCell state={cell?.state ?? null} title={`${row.name} · ${cell?.state ?? "No data"}`} compact={compact} /></td>)}</tr>)}</tbody></table></div>
}

function ScoreCell({ state, title, compact = false }: { state: string | null; title: string; compact?: boolean }) {
  const color = state ? `score-${state.toLowerCase()}` : "score-empty"
  return <div role="img" aria-label={title} title={title} className={`score-cell ${color} ${compact ? "score-cell-compact" : ""}`} />
}

function durationMilliseconds(duration: string) {
  const match = duration.match(/^(\d+)([smhd])$/)
  if (!match) return 24 * 60 * 60 * 1000
  const multipliers: Record<string, number> = { s: 1000, m: 60_000, h: 3_600_000, d: 86_400_000 }
  return Number(match[1] ?? 24) * (multipliers[match[2] ?? "h"] ?? 3_600_000)
}

function historyColumnLabel(date: Date | undefined) {
  if (!date) return ""
  return date.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" })
}

function InjectsView({ work, selectedId, selectedTeam, definition, submission, loading, error, onSelect, api, grader, theme, reload }: { work: InjectWork[]; selectedId: string; selectedTeam: string; definition: Inject | null; submission: Submission | null; loading: boolean; error: string; onSelect: (id: string, teamId: string) => void; api: ApiClient; grader: boolean; theme: "light" | "dark"; reload: () => void }) {
  const items = grader ? work.filter(item => item.submission.submitted || item.inject.external_grading) : work
  return <div className="grid h-full min-h-0 overflow-hidden border lg:grid-cols-[320px_1fr]">
    <aside className="min-h-0 overflow-y-auto border-b lg:border-b-0 lg:border-r"><div className="border-b px-4 py-3"><h1 className="font-semibold">{grader ? "To grade" : "Injects"}</h1><p className="text-xs text-muted-foreground">{grader ? "Submissions and external assignments across teams" : "Assignments for your team"}</p></div>
      {loading && !items.length ? <div className="space-y-2 p-3"><Skeleton className="h-14"/><Skeleton className="h-14"/></div> : items.length ? items.map(item => <button key={`${item.teamId}-${item.inject.id}`} onClick={() => onSelect(item.inject.id,item.teamId)} className={`block w-full border-b px-4 py-3 text-left hover:bg-muted/50 ${selectedId === item.inject.id && selectedTeam === item.teamId ? "bg-muted" : ""}`}><div className="flex items-center justify-between gap-2"><span className="truncate font-medium">{item.inject.name}</span>{grader && <span className="text-xs text-muted-foreground">{item.teamId}</span>}</div><div className="mt-1 flex items-center justify-between text-xs text-muted-foreground"><span>{item.inject.external_grading ? item.submission.published ? "Grade published" : grader ? item.submission.graded ? "Ready to publish" : "Needs grading" : "Awaiting external grade" : item.submission.submitted ? grader && !item.submission.graded ? "Needs grading" : grader && !item.submission.published ? "Ready to publish" : "Submitted" : item.inject.available ? "To do" : "Locked"}</span>{item.inject.availability?.due && <span>Due {new Date(item.inject.availability.due).toLocaleDateString()}</span>}</div></button>) : <p className="p-4 text-sm text-muted-foreground">{error || (grader ? "No submissions waiting." : "No injects assigned.")}</p>}
    </aside>
    <section className="min-h-0 min-w-0 overflow-y-auto p-4 lg:p-6">{error && <Alert variant="destructive" className="mb-4"><CircleAlert/><AlertDescription>{error}</AlertDescription></Alert>}{definition ? <><div className="mb-4 text-sm text-muted-foreground">{grader ? `Team: ${selectedTeam}` : "Assignment"}</div><InjectDetail key={`${selectedTeam}-${definition.id}`} inject={definition} submission={submission} api={api} team={selectedTeam} grader={grader} theme={theme} reload={reload}/></> : <div className="grid h-full min-h-64 place-items-center text-sm text-muted-foreground">{loading ? "Loading assignments?" : "Select an inject"}</div>}</section>
  </div>
}

function DocumentAttachment({ api, path, filename, title, theme }: { api: ApiClient; path: string; filename: string; title: string; theme: "light" | "dark" }) {
  const [document, setDocument] = useState<{ blob: Blob; url: string; filename: string; type: string } | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState("")

  useEffect(() => {
    let canceled = false
    let objectUrl = ""
    setDocument(null)
    setLoading(true)
    setError("")
    api.requestFile(path).then(file => {
      if (canceled) return
      const contentType = file.contentType.split(";")[0]?.trim().toLowerCase() ?? ""
      const suppliedName = filename.includes(".") ? filename : file.filename || filename
      const extension = suppliedName.match(/\.([a-z0-9]{1,8})$/i)?.[1]?.toLowerCase() || extensionForMime(contentType)
      const resolvedName = suppliedName.includes(".") ? suppliedName : `${suppliedName}.${extension || "bin"}`
      objectUrl = URL.createObjectURL(file.blob)
      setDocument({ blob: file.blob, url: objectUrl, filename: resolvedName, type: extension || contentType })
    }).catch(reason => {
      if (!canceled) setError(reason instanceof Error ? reason.message : "Could not load document")
    }).finally(() => { if (!canceled) setLoading(false) })
    return () => { canceled = true; if (objectUrl) URL.revokeObjectURL(objectUrl) }
  }, [api, path, filename])

  return <section className="overflow-hidden rounded-md border"><div className="flex items-center justify-between gap-3 border-b px-3 py-2"><h3 className="truncate text-sm font-medium">{document?.filename || title}</h3>{document && <Button size="sm" variant="outline" nativeButton={false} render={<a href={document.url} download={document.filename} />}><ArrowDownToLine data-icon="inline-start" />Download</Button>}</div>{loading ? <Skeleton className="h-96 w-full" /> : document ? <div className="h-[min(70vh,840px)] min-h-80"><FileViewer file={document.blob} filename={document.filename} type={document.type} options={{ autoRenderers: true, rendererMode: "replace", theme, styleIsolation: "shadow", toolbar: { position: "bottom-right", theme: false }, search: true, fit: "width" }} className="block h-full w-full" /></div> : <Alert variant="destructive" className="m-3"><CircleAlert /><AlertTitle>Document could not be previewed</AlertTitle><AlertDescription>{error}</AlertDescription></Alert>}</section>
}

function extensionForMime(mime: string) {
  const extensions: Record<string, string> = {
    "application/pdf": "pdf",
    "application/msword": "doc",
    "application/vnd.openxmlformats-officedocument.wordprocessingml.document": "docx",
    "text/plain": "txt"
  }
  return extensions[mime] ?? ""
}

function QuizCountdown({ seconds }: { seconds: number }) {
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const remaining = seconds % 60
  const time = hours > 0
    ? `${hours}:${String(minutes).padStart(2, "0")}:${String(remaining).padStart(2, "0")}`
    : `${minutes}:${String(remaining).padStart(2, "0")}`

  return <Badge variant={seconds === 0 ? "destructive" : "secondary"} role="timer"><Clock3 className="size-3.5" />{seconds === 0 ? "Time expired" : `Time remaining ${time}`}</Badge>
}

function InjectDetail({ inject, submission, api, team, grader, theme, reload }: { inject: Inject; submission: Submission | null; api: ApiClient; team: string; grader: boolean; theme: "light" | "dark"; reload: () => void }) {
  const [answers, setAnswers] = useState<Record<string, unknown>>({})
  const [text, setText] = useState("")
  const [file, setFile] = useState<File | null>(null)
  const [score, setScore] = useState("")
  const [manualScores, setManualScores] = useState<Record<string, string>>({})
  const [feedback, setFeedback] = useState("")
  const [published, setPublished] = useState(false)
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState("")
  const [localError, setLocalError] = useState("")
  const [clockNow, setClockNow] = useState(Date.now)
  const quizTimeLimitSeconds = inject.quiz?.time_limit_seconds ?? 0
  const quizStartedAt = inject.quiz?.started_at
  const quizRemainingSeconds = quizTimeLimitSeconds > 0 && quizStartedAt
    ? Math.max(0, Math.ceil((Date.parse(quizStartedAt) + quizTimeLimitSeconds * 1000 - clockNow) / 1000))
    : null
  useEffect(() => { setAnswers(submissionAnswers(submission)); setText(""); setFile(null); setMessage(""); setLocalError(""); setScore(submission?.score === undefined ? "" : String(submission.score)); setManualScores(Object.fromEntries(Object.entries(submission?.manual_scores ?? {}).map(([id, value]) => [id, String(value)]))); setFeedback(submission?.feedback ?? ""); setPublished(submission?.published ?? false) }, [inject.id, submission])
  useEffect(() => {
    if (quizTimeLimitSeconds <= 0 || !quizStartedAt) return
    const interval = window.setInterval(() => setClockNow(Date.now()), 1000)
    return () => window.clearInterval(interval)
  }, [quizTimeLimitSeconds, quizStartedAt])
  const apiPath = `/teams/${encodeURIComponent(team)}/injects/${encodeURIComponent(inject.id)}`
  const submit = async (event: React.FormEvent) => {
    event.preventDefault(); setBusy(true); setLocalError(""); setMessage("")
    try {
      let body: BodyInit
      let headers: HeadersInit | undefined
      if (inject.quiz) { body = JSON.stringify({ answers }); headers = { "Content-Type": "application/json" } }
      else if (inject.document_upload) { if (!file) throw new Error("Choose a file before submitting."); const form = new FormData(); form.append("file", file); body = form }
      else { if (!text.trim()) throw new Error("Enter your response before submitting."); body = JSON.stringify({ text }); headers = { "Content-Type": "application/json" } }
      await api.request(`${apiPath}/submissions`, { method: "POST", body, headers })
      setMessage("Submission received."); reload()
    } catch (e) { setLocalError(e instanceof Error ? e.message : "Submission failed") }
    finally { setBusy(false) }
  }
  const startNewAttempt = async () => {
    setBusy(true); setLocalError(""); setMessage("")
    try {
      await api.request(`${apiPath}/attempts`, { method: "POST" })
      setAnswers({}); setText(""); setFile(null); setMessage("New attempt started.")
      reload()
    } catch (e) { setLocalError(e instanceof Error ? e.message : "Could not start a new attempt") }
    finally { setBusy(false) }
  }
  const manualQuizPoints = Object.values(manualScores).reduce((total, value) => total + (value === "" ? 0 : Number(value)), 0)
  const savedManualPoints = Object.values(submission?.manual_scores ?? {}).reduce((total, value) => total + value, 0)
  const finalScore = inject.quiz ? Number(submission?.score ?? 0) - savedManualPoints + manualQuizPoints : Number(score)
  const totalPoints = inject.quiz ? quizMaximumPoints(inject.quiz.questions) : inject.document_upload?.points ?? inject.external_grading?.points ?? 0
  const downloadQuizSubmission = () => {
    if (!inject.quiz || !submission?.submitted) return
    let answers: Record<string, unknown> = {}
    try {
      const parsed = JSON.parse(submission.response ?? "{}") as unknown
      if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) answers = parsed as Record<string, unknown>
    } catch { /* Keep malformed stored answers available in the export. */ }
    const exportData = {
      team_id: team,
      inject_id: inject.id,
      inject_name: inject.name,
      attempt_number: submission.attempt_number ?? 1,
      submitted_by: submission.submitted_by,
      submitted_at: submission.submitted_at,
      answers,
      raw_response: submission.response ?? "",
      grading: {
        graded: submission.graded ?? false,
        published: submission.published ?? false,
        score: submission.score ?? null,
        total_points: totalPoints,
        manual_scores: submission.manual_scores ?? {},
        feedback: submission.feedback ?? ""
      }
    }
    const objectUrl = URL.createObjectURL(new Blob([JSON.stringify(exportData, null, 2)], { type: "application/json" }))
    const link = document.createElement("a")
    link.href = objectUrl
    link.download = `${team}-${inject.id}-attempt-${submission.attempt_number ?? 1}.json`.replace(/[^a-z0-9._-]/gi, "_")
    link.click()
    window.setTimeout(() => URL.revokeObjectURL(objectUrl), 1000)
  }
  const postGrade = async () => { setBusy(true); setLocalError(""); setMessage(""); try { if (!Number.isFinite(finalScore)) throw new Error("Enter a valid numeric score."); await api.request(`${apiPath}/grade`, { method: "POST", body: JSON.stringify({ score: finalScore, feedback, published, manual_scores: Object.fromEntries(Object.entries(manualScores).map(([id, value]) => [id, value === "" ? 0 : Number(value)])) }) }); setMessage("Grade saved."); reload() } catch (e) { setLocalError(e instanceof Error ? e.message : "Could not save grade") } finally { setBusy(false) } }
  return <Card><CardHeader><div className="flex flex-wrap items-start justify-between gap-4"><div><Badge variant="outline" className="mb-3">{inject.external_grading ? "External grade" : inject.quiz ? "Quiz" : inject.document_upload ? "File submission" : "Written response"}</Badge><CardTitle className="text-xl">{inject.name}</CardTitle><CardDescription className="mt-1">{inject.description}</CardDescription></div><div className="flex items-center gap-2"><Badge variant={inject.available ? "default" : "outline"}>{inject.available ? "Available" : "Not available"}</Badge>{quizRemainingSeconds !== null && !grader && <QuizCountdown seconds={quizRemainingSeconds} />}</div></div></CardHeader><CardContent className="flex flex-col gap-5">
    {inject.instructions?.text && <div className="whitespace-pre-wrap rounded-xl bg-muted/50 p-4 text-sm leading-6">{inject.instructions.text}</div>}{inject.instructions?.document_url && <DocumentAttachment api={api} path={inject.instructions.document_url} filename="Instructions" title="Instructions" theme={theme} />}
    {submission && <Alert><CheckCircle2 /><AlertTitle>{submission.published ? "Grade published" : inject.external_grading ? "External grade pending" : submission.submitted ? "Submission received" : "No submission yet"}</AlertTitle><AlertDescription>{submission.submitted_at ? `Submitted ${new Date(submission.submitted_at).toLocaleString()}. ` : ""}{submission.published ? `Published grade: ${submission.score ?? "graded"}. ${submission.feedback || ""}` : inject.external_grading ? "This assignment is completed outside the dashboard." : submission.submitted ? "Your team can see submission status; grades appear when published." : ""}</AlertDescription></Alert>}
    {!!submission?.attempts?.length && <details className="rounded-lg border px-4 py-3"><summary className="cursor-pointer text-sm font-medium">Previous attempts ({submission.attempts.length})</summary><div className="mt-3 divide-y">{submission.attempts.map(attempt => <div key={attempt.attempt_number} className="py-3 text-sm"><div className="mb-2 flex justify-between text-xs text-muted-foreground"><span>Attempt {attempt.attempt_number}</span><span>{new Date(attempt.submitted_at).toLocaleString()}</span></div>{attempt.response ? <pre className="overflow-x-auto whitespace-pre-wrap font-mono text-xs">{formatResponse(attempt.response)}</pre> : attempt.file_name || "No response"}</div>)}</div></details>}
    {!grader && submission?.submitted && submission.file_name && submission.file_url && <DocumentAttachment api={api} path={submission.file_url} filename={submission.file_name} title="Your submission" theme={theme} />}
    {!grader && !inject.external_grading && <form onSubmit={submit} className="flex flex-col gap-8">{inject.quiz?.questions.map(question => <QuizQuestion key={question.id} question={question} value={answers[String(question.id)]} disabled={submission?.submitted ?? false} onChange={value => setAnswers(current => ({ ...current, [String(question.id)]: value }))} />)}{inject.document_upload && <FieldGroup><Field><FieldLabel htmlFor="inject-file">Upload work</FieldLabel><Input id="inject-file" type="file" disabled={submission?.submitted} accept={inject.document_upload.allowed_file_types?.map(ext => ext.startsWith(".") ? ext : `.${ext}`).join(",")} onChange={e => setFile(e.target.files?.[0] ?? null)} /><FieldDescription>Allowed: {inject.document_upload.allowed_file_types?.join(", ") || "Configured file types"}. Maximum {inject.document_upload.max_file_size_bytes ? `${Math.round(inject.document_upload.max_file_size_bytes / 1024 / 1024)} MB` : "configured size"}.</FieldDescription></Field></FieldGroup>}{inject.available && !submission?.submitted && <Button type="submit" disabled={busy || (!!inject.quiz && quizRemainingSeconds === 0)}>{busy ? "Submitting\u2026" : inject.quiz && quizRemainingSeconds === 0 ? "Time expired" : "Submit work"}<Send data-icon="inline-end" /></Button>}{inject.available && submission?.submitted && inject.allow_multiple_attempts && <Button type="button" onClick={() => void startNewAttempt()} disabled={busy}>Start new attempt</Button>}</form>}
    {grader && <div className="flex flex-col gap-4"><Separator /><div className="flex flex-wrap items-start justify-between gap-3"><div><div className="font-medium">{inject.external_grading ? "External assignment grade" : "Grade submission"}</div><p className="text-sm text-muted-foreground">{inject.external_grading ? "Enter a score and optional feedback for work completed outside this dashboard." : "Review each answer, assign points for written responses, then publish the final grade."}</p></div>{inject.quiz && submission?.submitted && <Button type="button" size="sm" variant="outline" onClick={downloadQuizSubmission}><ArrowDownToLine data-icon="inline-start" />Download quiz JSON</Button>}</div>{submission?.submitted ? inject.quiz ? <QuizGradingReview inject={inject} submission={submission} manualScores={manualScores} setManualScores={setManualScores} /> : <div className="rounded-lg border p-4 text-sm">{submission.file_name && submission.file_url ? <DocumentAttachment api={api} path={submission.file_url} filename={submission.file_name} title="Team submission" theme={theme} /> : submission.response ? <pre className="overflow-x-auto whitespace-pre-wrap font-mono text-xs">{formatResponse(submission.response)}</pre> : "Submitted"}<div className="mt-3 text-xs text-muted-foreground">By {submission.submitted_by} · {submission.submitted_at ? new Date(submission.submitted_at).toLocaleString() : ""}</div></div> : !inject.external_grading && <p className="text-sm text-muted-foreground">No team submission has been received yet.</p>}{(submission?.submitted || inject.external_grading) && <><FieldGroup>{inject.quiz ? <Field><FieldLabel>Final grade</FieldLabel><div className="rounded-md border bg-muted/40 px-3 py-2 text-lg font-semibold tabular-nums">{Number.isFinite(finalScore) ? finalScore : 0} <span className="font-normal text-muted-foreground">/ {totalPoints} points</span></div><FieldDescription>Auto-graded points plus any written response points awarded.</FieldDescription></Field> : <Field><FieldLabel htmlFor="grade-score">Final grade</FieldLabel><div className="flex items-center gap-2"><Input className="w-24 text-right tabular-nums" id="grade-score" type="number" step="any" value={score} onChange={e => setScore(e.target.value)} /><span className="whitespace-nowrap text-sm text-muted-foreground">/ {totalPoints} points</span></div></Field>}<Field><FieldLabel htmlFor="grade-feedback">Feedback for the team</FieldLabel><Textarea id="grade-feedback" rows={3} value={feedback} onChange={e => setFeedback(e.target.value)} /></Field><Field orientation="horizontal" className="items-center justify-between rounded-lg border p-3"><div><FieldLabel htmlFor="publish-grade">Publish grade to team</FieldLabel><FieldDescription>Until published, the team only sees that a submission was received.</FieldDescription></div><Switch id="publish-grade" checked={published} onCheckedChange={setPublished} /></Field></FieldGroup><Button onClick={() => void postGrade()} disabled={busy}>{busy ? "Saving…" : submission?.graded ? "Update grade" : "Save grade"}<Check data-icon="inline-end" /></Button></>}</div>}
    {localError && <Alert variant="destructive"><CircleAlert /><AlertDescription>{localError}</AlertDescription></Alert>}{message && <Alert><CheckCircle2 /><AlertDescription>{message}</AlertDescription></Alert>}
  </CardContent><CardFooter className="justify-between border-t pt-4 text-xs text-muted-foreground"><span>{inject.availability?.due ? `Due ${new Date(inject.availability.due).toLocaleString()}` : "No due date"}</span>{quizRemainingSeconds !== null && !grader && <QuizCountdown seconds={quizRemainingSeconds} />}</CardFooter></Card>
}

function shuffledOrder(length: number) {
  const order = Array.from({ length }, (_, index) => index)
  for (let index = order.length - 1; index > 0; index--) {
    const target = Math.floor(Math.random() * (index + 1))
    const current = order[index]!
    order[index] = order[target]!
    order[target] = current
  }
  if (order.length > 1 && order.every((item, index) => item === index)) {
    const first = order[0]!
    order[0] = order[1]!
    order[1] = first
  }
  return order
}

function submissionAnswers(submission: Submission | null): Record<string, unknown> {
  if (!submission?.submitted || !submission.response) return {}
  try {
    const answers = JSON.parse(submission.response) as unknown
    return typeof answers === "object" && answers !== null && !Array.isArray(answers) ? answers as Record<string, unknown> : {}
  } catch { return {} }
}

function QuizGradingReview({ inject, submission, manualScores, setManualScores }: { inject: Inject; submission: Submission; manualScores: Record<string, string>; setManualScores: React.Dispatch<React.SetStateAction<Record<string, string>>> }) {
  let answers: Record<string, unknown> = {}
  try {
    const parsed = JSON.parse(submission.response ?? "{}") as unknown
    if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) answers = parsed as Record<string, unknown>
  } catch { /* Keep the review available if stored answer data is malformed. */ }

  return <div className="flex flex-col gap-3"><div className="flex items-center justify-between text-sm"><span className="font-medium">Answer review</span><span className="text-muted-foreground">Attempt {submission.attempt_number ?? 1} · {submission.submitted_by}</span></div>{inject.quiz?.questions.map(question => {
    const answer = answers[String(question.id)]
    const manual = question.text_input
    const maxPoints = manual?.points ?? 0
    const response = quizAnswerText(question, answer, false)
    const correct = quizAnswerText(question, undefined, true)
    const ordering = question.ordering
    const matching = question.matching
    const matchingMap = answer && typeof answer === "object" ? answer as Record<string, number> : {}
    const choices = question.multiple_choice?.choices ?? question.multiple_select?.choices
    const selectedChoices = Array.isArray(answer) ? answer : answer === undefined ? [] : [answer]
    const score = scoreQuizQuestion(question, answer)
    const orderAnswer = ordering && Array.isArray(answer) ? answer as number[] : []
    return <section key={question.id} className="rounded-md border p-4"><div className="flex flex-wrap items-start justify-between gap-3"><div><div className="font-medium">{question.question || `Question ${question.id + 1}`}</div><div className="mt-1 text-xs text-muted-foreground">{manual ? `Written response · up to ${maxPoints} points` : `Auto-graded · ${score.earned} / ${score.maximum} points`}</div></div>{manual && <div className="shrink-0"><label className="mb-1 block text-xs text-muted-foreground" htmlFor={`manual-score-${question.id}`}>Points awarded</label><div className="flex items-center gap-2"><Input className="w-20 text-right tabular-nums" id={`manual-score-${question.id}`} type="number" step="any" min={Math.min(0, maxPoints)} max={Math.max(0, maxPoints)} value={manualScores[String(question.id)] ?? ""} onChange={event => setManualScores(current => ({ ...current, [String(question.id)]: event.target.value }))} /><span className="whitespace-nowrap text-sm text-muted-foreground">/ {maxPoints} pts</span></div></div>}</div>{matching ? <div className="mt-3 overflow-hidden rounded border text-sm"><div className="hidden grid-cols-[1fr_1fr_1fr_2rem] gap-3 bg-muted/50 px-3 py-2 text-xs font-medium text-muted-foreground sm:grid"><span>Left item</span><span>Team match</span><span>Correct match</span><span /></div>{(matching.pairs ?? []).map(pair => { const selectedId = matchingMap[String(pair.id)]; const selected = matching.pairs?.find(option => option.id === selectedId); const isCorrect = selectedId === pair.id; return <div key={pair.id} className="grid gap-1 border-t px-3 py-2 first:border-t-0 sm:grid-cols-[1fr_1fr_1fr_2rem] sm:items-center sm:gap-3"><span className="font-medium">{pair.left}</span><span className="text-muted-foreground sm:text-foreground">{selected ? <><span className="mr-1 text-xs text-muted-foreground sm:hidden">Team match:</span>{selected.right}</> : <span className="italic">No match</span>}</span><span className="text-muted-foreground sm:text-foreground"><span className="mr-1 text-xs text-muted-foreground sm:hidden">Correct:</span>{pair.right}</span><span className={isCorrect ? "text-emerald-600 dark:text-emerald-400" : "text-destructive"}>{isCorrect ? <Check className="size-4" aria-label="Correct match" /> : <X className="size-4" aria-label="Incorrect match" />}</span></div>})}</div> : ordering ? <div className="mt-3 grid gap-3 text-sm sm:grid-cols-2"><div><div className="mb-1 text-xs font-medium uppercase tracking-wide text-muted-foreground">Submitted order</div><ol className="space-y-1">{orderAnswer.map((itemId, position) => <li key={`${position}-${itemId}`} className={`flex items-start gap-2 rounded p-2 ${itemId === ordering.items[position]?.id ? "bg-emerald-500/10" : "bg-destructive/10"}`}><span className="w-5 shrink-0 text-muted-foreground">{position + 1}.</span><span className="min-w-0 flex-1">{ordering.items.find(item => item.id === itemId)?.text ?? "Unknown item"}</span><span className="text-xs text-muted-foreground">{itemId === ordering.items[position]?.id ? "Correct" : "Out of order"}</span></li>)}</ol></div><div><div className="mb-1 text-xs font-medium uppercase tracking-wide text-muted-foreground">Correct order</div><ol className="space-y-1">{ordering.items.map((item, position) => <li key={item.id} className="flex gap-2 rounded bg-muted/40 p-2"><span className="w-5 shrink-0 text-muted-foreground">{position + 1}.</span>{item.text}</li>)}</ol></div></div> : choices ? <ul className="mt-3 space-y-1">{choices.map(choice => <li key={choice.id} className="flex items-center gap-2 rounded bg-muted/30 px-3 py-2 text-sm"><span className={choice.is_correct ? "text-emerald-600 dark:text-emerald-400" : "text-destructive"}>{choice.is_correct ? <Check className="size-4" aria-label="Correct option" /> : <X className="size-4" aria-label="Incorrect option" />}</span><span className="min-w-0 flex-1">{choice.text}</span><span className="text-xs text-muted-foreground">{selectedChoices.includes(choice.id) ? "Selected" : ""}</span></li>)}</ul> : <div className="mt-3 grid gap-3 text-sm sm:grid-cols-2"><div><div className="mb-1 text-xs font-medium uppercase tracking-wide text-muted-foreground">Team answer</div><div className="rounded bg-muted/40 p-2">{response || <span className="italic text-muted-foreground">No answer</span>}</div></div>{!manual && <div><div className="mb-1 text-xs font-medium uppercase tracking-wide text-muted-foreground">Correct answer</div><div className="rounded bg-muted/40 p-2">{correct}</div></div>}</div>}</section>
  })}</div>
}

function scoreQuizQuestion(question: QuizQuestionType, answer: unknown) {
  let earned = 0
  let maximum = 0
  if (question.multiple_choice) {
    maximum = Math.max(0, question.multiple_choice.points)
    const selected = question.multiple_choice.choices.find(choice => choice.id === answer)
    if (selected?.is_correct) earned = question.multiple_choice.points
  } else if (question.multiple_select) {
    const choices = question.multiple_select.choices
    const selectedIds = Array.isArray(answer) ? answer : []
    const raw = choices.filter(choice => selectedIds.includes(choice.id)).reduce((total, choice) => total + (choice.is_correct ? question.multiple_select!.points_for_correct : question.multiple_select!.points_for_incorrect), 0)
    earned = Math.max(raw, question.multiple_select.minimum_points_for_question)
    maximum = Math.max(choices.filter(choice => choice.is_correct).length * Math.max(0, question.multiple_select.points_for_correct), question.multiple_select.minimum_points_for_question)
  } else if (question.true_false) {
    maximum = Math.max(0, question.true_false.points)
    if (answer === question.true_false.correct_answer) earned = question.true_false.points
  } else if (question.number_input) {
    maximum = Math.max(0, question.number_input.points)
    const margin = question.number_input.margin_of_error
    const number = typeof answer === "number" ? answer : Number.NaN
    if ((question.number_input.correct_answers ?? []).some(correct => number >= correct - (margin?.below ?? 0) && number <= correct + (margin?.above ?? 0))) earned = question.number_input.points
  } else if (question.matching) {
    const pairs = question.matching.pairs ?? []
    const mapping = answer && typeof answer === "object" ? answer as Record<string, number> : {}
    const raw = pairs.reduce((total, pair, index) => total + (mapping[String(pair.id)] === index ? question.matching!.points_for_correct ?? 0 : question.matching!.points_for_incorrect ?? 0), 0)
    earned = Math.max(raw, question.matching.minimum_points_for_question ?? 0)
    maximum = Math.max(pairs.length * (question.matching.points_for_correct ?? 0), question.matching.minimum_points_for_question ?? 0)
  } else if (question.ordering) {
    const ordering = question.ordering
    const order = Array.isArray(answer) ? answer : []
    const raw = ordering.items.reduce((total, item, position) => total + (order[position] === item.id ? ordering.points_for_correct ?? 0 : ordering.points_for_incorrect ?? 0), 0)
    earned = Math.max(raw, ordering.minimum_points_for_question ?? 0)
    maximum = Math.max(ordering.items.length * (ordering.points_for_correct ?? 0), ordering.minimum_points_for_question ?? 0)
  }
  return { earned, maximum }
}

function quizMaximumPoints(questions: QuizQuestionType[]) {
  return questions.reduce((total, question) => total + (question.text_input ? Math.max(0, question.text_input.points) : scoreQuizQuestion(question, undefined).maximum), 0)
}

function quizAnswerText(question: QuizQuestionType, answer: unknown, correct: boolean): string {
  if (question.multiple_choice) {
    const selected = correct ? question.multiple_choice.choices.filter(choice => choice.is_correct).map(choice => choice.text) : question.multiple_choice.choices.filter(choice => choice.id === answer).map(choice => choice.text)
    return selected.join(", ")
  }
  if (question.multiple_select) {
    const ids = correct ? question.multiple_select.choices.filter(choice => choice.is_correct).map(choice => choice.id) : Array.isArray(answer) ? answer : []
    return question.multiple_select.choices.filter(choice => ids.includes(choice.id)).map(choice => choice.text).join(", ")
  }
  if (question.true_false) return correct ? String(question.true_false.correct_answer) : typeof answer === "boolean" ? String(answer) : ""
  if (question.number_input) return correct ? (question.number_input.correct_answers ?? []).join(", ") : answer === undefined || answer === null ? "" : String(answer)
  if (question.text_input) return typeof answer === "string" ? answer : ""
  if (question.ordering) {
    const ids = correct ? question.ordering.items.map(item => item.id) : Array.isArray(answer) ? answer : []
    return ids.map(id => question.ordering!.items.find(item => item.id === id)?.text).filter(Boolean).join(" → ")
  }
  if (question.matching) {
    const pairs = question.matching.pairs ?? []
    const mapping = answer && typeof answer === "object" ? answer as Record<string, number> : {}
    return pairs.map((pair, index) => `${pair.left} → ${pairs.find(candidate => candidate.id === (correct ? index : mapping[String(pair.id)]))?.right ?? "—"}`).join(" · ")
  }
  return ""
}

function QuizQuestion({ question, value, disabled = false, onChange }: { question: NonNullable<Inject["quiz"]>["questions"][number]; value: unknown; disabled?: boolean; onChange: (value: unknown) => void }) {
  const prompt = question.question || `Question ${question.id + 1}`
  const choiceSet = question.multiple_choice?.choices || question.multiple_select?.choices
  const orderingItems = question.ordering?.items
  const [initialOrder] = useState(() => shuffledOrder(orderingItems?.length ?? 0))
  const matchingPairs = question.matching?.pairs ?? []
  const mapping = typeof value === "object" && value ? value as Record<string, number> : {}
  const order = Array.isArray(value) && orderingItems ? value as number[] : initialOrder
  const hasMatchingOrder = matchingPairs.length > 0 && matchingPairs.every(pair => Number.isInteger(mapping[String(pair.id)])) && new Set(matchingPairs.map(pair => mapping[String(pair.id)])).size === matchingPairs.length
  const matchingOrder = hasMatchingOrder ? matchingPairs.map(pair => mapping[String(pair.id)]!) : matchingPairs.map(pair => pair.id).reverse()

  useEffect(() => {
    if (orderingItems && !Array.isArray(value)) onChange(initialOrder)
    if (matchingPairs.length && !hasMatchingOrder) onChange(Object.fromEntries(matchingPairs.map((pair, index) => [String(pair.id), matchingOrder[index]])))
  }, [question.id, orderingItems, initialOrder, matchingPairs, hasMatchingOrder, matchingOrder, value, onChange])

  const moveOrderItem = (itemId: number, targetId: number, after = false) => {
    const next = [...order]
    const from = next.indexOf(itemId)
    if (from < 0 || !next.includes(targetId) || from === next.indexOf(targetId)) return
    next.splice(from, 1)
    const target = next.indexOf(targetId)
    next.splice(target + (after ? 1 : 0), 0, itemId)
    onChange(next)
  }
  const moveMatchingOption = (optionId: number, targetId: number, after = false) => {
    const next = [...matchingOrder]
    const from = next.indexOf(optionId)
    if (from < 0 || !next.includes(targetId) || from === next.indexOf(targetId)) return
    next.splice(from, 1)
    const target = next.indexOf(targetId)
    next.splice(target + (after ? 1 : 0), 0, optionId)
    onChange(Object.fromEntries(matchingPairs.map((pair, index) => [String(pair.id), next[index]])))
  }

  return <FieldGroup className="gap-4 border-b pb-7 last:border-0"><Field><FieldLabel className="text-base">{prompt}</FieldLabel>
    {choiceSet && <div className="flex flex-col gap-2">{choiceSet.map(choice => <label key={choice.id} className="flex items-center gap-3 rounded-lg border p-3 text-sm"><input disabled={disabled} type={question.multiple_select ? "checkbox" : "radio"} name={`q-${question.id}`} checked={question.multiple_select ? Array.isArray(value) && value.includes(choice.id) : value === choice.id} onChange={event => { if (question.multiple_select) { const list = Array.isArray(value) ? value as number[] : []; onChange(event.target.checked ? [...list, choice.id] : list.filter(id => id !== choice.id)) } else onChange(choice.id) }} />{choice.text}</label>)}</div>}
    {question.true_false && <Select disabled={disabled} value={typeof value === "boolean" ? String(value) : ""} onValueChange={answer => onChange(answer === "true")}><SelectTrigger><SelectValue placeholder="Choose true or false" /></SelectTrigger><SelectContent><SelectGroup><SelectItem value="true">True</SelectItem><SelectItem value="false">False</SelectItem></SelectGroup></SelectContent></Select>}
    {question.number_input && <Input disabled={disabled} type="number" value={typeof value === "number" ? value : ""} onChange={e => onChange(e.target.value === "" ? undefined : Number(e.target.value))} />}
    {question.text_input && <Textarea disabled={disabled} rows={3} value={typeof value === "string" ? value : ""} onChange={e => onChange(e.target.value)} />}
    {matchingPairs.length > 0 && <><p className="text-xs text-muted-foreground">Drag the right-side choices to arrange each row. Use arrow keys while focused.</p><div className="grid gap-2 sm:grid-cols-2"><div className="flex flex-col gap-2">{matchingPairs.map(pair => <div key={pair.id} className="flex min-h-12 items-center rounded-md border bg-muted/30 p-3 text-sm">{pair.left}</div>)}</div><div className="flex flex-col gap-2" aria-label="Drag right-side answers to match each row">{matchingOrder.map((optionId, index) => { const option = matchingPairs.find(pair => pair.id === optionId); if (!option) return null; return <button key={optionId} type="button" disabled={disabled} draggable={!disabled} onDragStart={event => event.dataTransfer.setData("text/plain", String(optionId))} onDragOver={event => event.preventDefault()} onDrop={event => { event.preventDefault(); const draggedId = Number(event.dataTransfer.getData("text/plain")); const bounds = event.currentTarget.getBoundingClientRect(); moveMatchingOption(draggedId, optionId, event.clientY > bounds.top + bounds.height / 2) }} onKeyDown={event => { if (event.key !== "ArrowUp" && event.key !== "ArrowDown") return; event.preventDefault(); const target = index + (event.key === "ArrowUp" ? -1 : 1); if (target >= 0 && target < matchingOrder.length) { const next = [...matchingOrder]; [next[index], next[target]] = [next[target]!, next[index]!]; onChange(Object.fromEntries(matchingPairs.map((pair, row) => [String(pair.id), next[row]]))) } }} className="flex min-h-12 cursor-grab items-center gap-2 rounded-md border p-3 text-left text-sm hover:bg-muted/40 active:cursor-grabbing disabled:cursor-default disabled:opacity-100"><GripVertical className="size-4 shrink-0 text-muted-foreground" />{option.right}</button> })}</div></div></>}
    {orderingItems && <><p className="text-xs text-muted-foreground">Drag items or use the arrow keys to set their order.</p><div className="flex flex-col gap-2" aria-label="Drag items to set their order">{order.map(itemId => { const item = orderingItems[itemId]; if (!item) return null; return <button key={itemId} type="button" disabled={disabled} draggable={!disabled} onDragStart={event => event.dataTransfer.setData("text/plain", String(itemId))} onDragOver={event => event.preventDefault()} onDrop={event => { event.preventDefault(); const draggedId = Number(event.dataTransfer.getData("text/plain")); const bounds = event.currentTarget.getBoundingClientRect(); moveOrderItem(draggedId, itemId, event.clientY > bounds.top + bounds.height / 2) }} onKeyDown={event => { if (event.key !== "ArrowUp" && event.key !== "ArrowDown") return; event.preventDefault(); const current = order.indexOf(itemId); const target = current + (event.key === "ArrowUp" ? -1 : 1); if (target >= 0 && target < order.length) { const next = [...order]; [next[current], next[target]] = [next[target]!, next[current]!]; onChange(next) } }} className="flex min-h-12 cursor-grab items-center gap-3 rounded-md border p-3 text-left text-sm hover:bg-muted/40 active:cursor-grabbing disabled:cursor-default disabled:opacity-100"><GripVertical className="size-4 shrink-0 text-muted-foreground" />{item.text}</button> })}</div></>}
  </Field></FieldGroup>
}

function StateDot({ state }: { state: string }) { return <span className={`size-2.5 shrink-0 rounded-full ${isGood(state) ? "bg-emerald-500" : isBad(state) ? "bg-destructive" : "bg-amber-500"}`} /> }
function stateVariant(state: string): "default" | "secondary" | "destructive" | "outline" { return isGood(state) ? "default" : isBad(state) ? "destructive" : "secondary" }
function isGood(state: string) { return ["pass", "up", "ok", "healthy", "success", "passed", "nominal"].includes(state.toLowerCase()) }
function isBad(state: string) { return ["down", "critical", "error", "failed", "failure"].includes(state.toLowerCase()) }
function formatResponse(response: string) { try { return JSON.stringify(JSON.parse(response), null, 2) } catch { return response } }

export default App
