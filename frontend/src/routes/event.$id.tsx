import { createFileRoute, Link, useParams } from "@tanstack/react-router";
import { AppShell } from "@/components/layout/AppShell";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { eventService, groupService } from "@/services/mockApi";
import { Button } from "@/components/ui/button";
import { Calendar, MapPin, Globe, Users, ArrowLeft } from "lucide-react";
import { cn } from "@/lib/utils";
import { toast } from "sonner";

export const Route = createFileRoute("/event/$id")({
  head: () => ({ meta: [{ title: "Event — fakebook" }] }),
  component: EventDetailsPage,
});

function EventDetailsPage() {
  const { id } = useParams({ from: "/event/$id" });
  const qc = useQueryClient();

  const { data: event, isLoading } = useQuery({
    queryKey: ["event", id],
    queryFn: () => eventService.get(id),
  });

  const { data: group } = useQuery({
    queryKey: ["group", String(event?.groupId)],
    queryFn: () => groupService.get(String(event!.groupId)),
    enabled: !!event?.groupId,
  });

  const toggle = useMutation({
    mutationFn: (response: "going" | "not_going") => eventService.respondToEvent(id, response),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["event", id] });
      qc.invalidateQueries({ queryKey: ["events"] });
    },
    onError: (err: any) => {
      toast.error("Failed to update: " + (err.message || "Unknown error"));
    },
  });

  if (isLoading) {
    return (
      <AppShell>
        <div className="max-w-3xl mx-auto">
          <div className="h-64 surface-card animate-pulse rounded-xl" />
          <div className="h-32 surface-card animate-pulse rounded-xl mt-4" />
        </div>
      </AppShell>
    );
  }

  if (!event) {
    return (
      <AppShell>
        <div className="max-w-3xl mx-auto surface-card p-12 text-center">
          <h2 className="text-lg font-bold">Event not found</h2>
          <p className="text-sm text-muted-foreground mt-1">This event may have been removed.</p>
          <Button asChild className="mt-4">
            <Link to="/events">Back to events</Link>
          </Button>
        </div>
      </AppShell>
    );
  }

  const date = new Date(event.startsAt);

  return (
    <AppShell>
      <div className="max-w-3xl mx-auto">
        <div className="mb-4">
          <Button variant="ghost" size="sm" asChild>
            <Link to="/events" className="gap-1.5">
              <ArrowLeft className="h-4 w-4" /> Back to events
            </Link>
          </Button>
        </div>

        <div className="surface-card overflow-hidden rounded-xl">
          <div className="relative h-48 sm:h-64 bg-muted">
            {event.cover ? (
              <img src={event.cover} alt="" className="w-full h-full object-cover" />
            ) : (
              <div className="w-full h-full flex items-center justify-center">
                <Calendar className="h-16 w-16 text-muted-foreground/30" />
              </div>
            )}
            <div className="absolute top-4 left-4 rounded-lg bg-background/90 backdrop-blur px-3 py-2 text-center min-w-[56px]">
              <div className="text-xs uppercase tracking-wider text-muted-foreground font-semibold">
                {date.toLocaleString(undefined, { month: "short" })}
              </div>
              <div className="text-2xl font-bold leading-none">{date.getDate()}</div>
            </div>
          </div>

          <div className="p-6 sm:p-8">
            <h1 className="text-2xl sm:text-3xl font-bold tracking-tight">{event.title}</h1>

            {event.description && (
              <p className="mt-3 text-muted-foreground whitespace-pre-wrap">{event.description}</p>
            )}

            <div className="mt-6 space-y-3 text-sm">
              <div className="flex items-center gap-3">
                <Calendar className="h-5 w-5 text-muted-foreground shrink-0" />
                <div>
                  <div className="font-medium">
                    {date.toLocaleString(undefined, {
                      weekday: "long", month: "long", day: "numeric", year: "numeric",
                    })}
                  </div>
                  <div className="text-muted-foreground">
                    {date.toLocaleString(undefined, { hour: "numeric", minute: "2-digit" })}
                    {event.endsAt && (
                      <> – {new Date(event.endsAt).toLocaleString(undefined, { hour: "numeric", minute: "2-digit" })}</>
                    )}
                  </div>
                </div>
              </div>

              <div className="flex items-center gap-3">
                {event.online ? (
                  <Globe className="h-5 w-5 text-muted-foreground shrink-0" />
                ) : (
                  <MapPin className="h-5 w-5 text-muted-foreground shrink-0" />
                )}
                <div>
                  <div className="font-medium">{event.online ? "Online" : "In-person"}</div>
                  {event.location && <div className="text-muted-foreground">{event.location}</div>}
                </div>
              </div>

              <div className="flex items-center gap-3">
                <Users className="h-5 w-5 text-muted-foreground shrink-0" />
                <div>
                  <span className="font-medium">{event.attendees}</span>{" "}
                  <span className="text-muted-foreground">going</span>
                </div>
              </div>

              {group && (
                <div className="flex items-center gap-3">
                  <div className="h-5 w-5 text-muted-foreground shrink-0 grid place-items-center text-xs font-bold border rounded">
                    {group.name?.charAt(0) || "G"}
                  </div>
                  <div>
                    <span className="text-muted-foreground">Hosted by </span>
                    <Link
                      to="/groupcomp/$id"
                      params={{ id: String(group.id) }}
                      className="font-medium hover:underline"
                    >
                      {group.name}
                    </Link>
                  </div>
                </div>
              )}
            </div>

            <div className="mt-6 flex gap-3">
              <Button
                size="lg"
                variant={event.response === "going" ? "default" : "outline"}
                onClick={() => toggle.mutate("going")}
                disabled={toggle.isPending}
                className={cn("flex-1 sm:flex-none")}
              >
                {event.response === "going" ? "Going ✓" : "Going"}
              </Button>
              <Button
                size="lg"
                variant={event.response === "not_going" ? "secondary" : "outline"}
                onClick={() => toggle.mutate("not_going")}
                disabled={toggle.isPending}
                className={cn("flex-1 sm:flex-none")}
              >
                {event.response === "not_going" ? "Not going ✗" : "Not going"}
              </Button>
            </div>
          </div>
        </div>
      </div>
    </AppShell>
  );
}
