import { useState, useRef } from "react";
import { createFileRoute, useParams, useNavigate } from "@tanstack/react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Users,
  MessageSquare,
  Settings,
  Search,
  Plus,
  MoreHorizontal,
  Loader2,
  AlertCircle,
  Heart,
  MessageCircle,
  Send,
  Image,
  X,
} from "lucide-react";
import { AppShell } from "@/components/layout/AppShell";
import { groupService, userService } from "@/services/mockApi";
import type { Post, User, Comment } from "@/types";
import { Button } from "@/components/ui/button";
import { fmtCount } from "@/lib/format";
import { imageUrl } from "@/lib/image";
import { uploadFile } from "@/services/apiClient";

type GroupPost = Post & {
  author?: {
    firstName?: string;
    lastName?: string;
    avatar?: string;
  };
};

type GroupMember = User & {
  role: string;
  firstName?: string;
  lastName?: string;
};

type GroupComment = Comment & {
  author?: {
    firstName?: string;
    lastName?: string;
    avatar?: string;
  };
};

export const Route = createFileRoute("/groupcomp/$id")({
  head: () => ({ meta: [{ title: "Group Test Component — fakebook" }] }),
  component: GroupPage,
});

function GroupPage() {
  const { id } = useParams({ from: "/groupcomp/$id" });
  const navigate = useNavigate();
  const [activeTab, setActiveTab] = useState("posts");
  const [newPostText, setNewPostText] = useState("");
  const [newPostImage, setNewPostImage] = useState("");
  const [newPostUploading, setNewPostUploading] = useState(false);
  const [expandedComments, setExpandedComments] = useState<Set<string>>(new Set());
  const [commentInputs, setCommentInputs] = useState<Record<string, string>>({});
  const [commentImages, setCommentImages] = useState<Record<string, string>>({});
  const qc = useQueryClient();
  const newPostFileRef = useRef<HTMLInputElement>(null);

  const goToGroupChat = useMutation({
    mutationFn: () => {
      if (group?.conversationId) {
        navigate({ to: "/messages/$id", params: { id: group.conversationId } });
        return Promise.resolve(null);
      }
      return groupService.getOrCreateConversation(id);
    },
    onSuccess: (conv) => {
      if (conv) {
        navigate({ to: "/messages/$id", params: { id: conv.id } });
      }
    },
  });

  const { data: group, isLoading, error } = useQuery({
    queryKey: ["group", id],
    queryFn: () => groupService.get(id),
  });

  const canViewPosts = group?.membership === "member" || group?.membership === "owner";
  const canPost = group?.membership === "member" || group?.membership === "owner";

  const { data: posts = [] } = useQuery({
    queryKey: ["group-posts", id],
    queryFn: async () => (await groupService.getPosts(id)) as GroupPost[],
    enabled: Boolean(canViewPosts),
  });

  const { data: members = [] } = useQuery({
    queryKey: ["group-members", id],
    queryFn: async () => (await groupService.getMembers(id)) as GroupMember[],
    enabled: Boolean(group),
  });

  const join = useMutation({
    mutationFn: () => groupService.join(id),
    onSuccess: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: ["group", id] }),
        qc.invalidateQueries({ queryKey: ["groups"] }),
        qc.invalidateQueries({ queryKey: ["group-posts", id] }),
      ]);
    },
  });

  const leave = useMutation({
    mutationFn: () => groupService.leave(id),
    onSuccess: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: ["group", id] }),
        qc.invalidateQueries({ queryKey: ["groups"] }),
        qc.invalidateQueries({ queryKey: ["group-posts", id] }),
      ]);
    },
  });

  const [searchQuery, setSearchQuery] = useState("");
  const [invitedUsers, setInvitedUsers] = useState<Set<string>>(new Set());

  const { data: searchResults = [] } = useQuery({
    queryKey: ["search-users", searchQuery],
    queryFn: () => userService.listUsers(searchQuery || undefined),
    enabled: searchQuery.length > 0,
  });

  const sendInvite = useMutation({
    mutationFn: (userId: string) => groupService.invite(id, userId),
    onSuccess: (_data, userId) => {
      setInvitedUsers((prev) => new Set(prev).add(userId));
      setSearchQuery("");
      qc.invalidateQueries({ queryKey: ["group", id] });
    },
  });

  const createPost = useMutation({
    mutationFn: (text: string) => groupService.createPost(id, { text }),
    onSuccess: async () => {
      setNewPostText("");
      await qc.invalidateQueries({ queryKey: ["group-posts", id] });
    },
  });

  const toggleLike = useMutation({
    mutationFn: (postId: string) => groupService.toggleLike(id, postId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["group-posts", id] });
    },
  });

  const addComment = useMutation({
    mutationFn: ({ postId, content }: { postId: string; content: string }) =>
      groupService.addComment(id, postId, content),
    onSuccess: async (_data, variables) => {
      setCommentInputs((prev) => ({ ...prev, [variables.postId]: "" }));
      await qc.invalidateQueries({ queryKey: ["group-posts", id] });
      await qc.invalidateQueries({ queryKey: ["group-comments", id] });
    },
  });

  const tabs = [
    { id: "posts", label: "Posts", icon: MessageSquare },
    { id: "members", label: "Members", icon: Users },
    { id: "settings", label: "Settings", icon: Settings },
  ];

  function toggleComments(postId: string) {
    setExpandedComments((prev) => {
      const next = new Set(prev);
      if (next.has(postId)) next.delete(postId);
      else next.add(postId);
      return next;
    });
  }

  if (isLoading) {
    return (
      <AppShell>
        <div className="h-64 surface-card animate-pulse" />
      </AppShell>
    );
  }

  if (error || !group) {
    return (
      <AppShell>
        <div className="surface-card p-6 flex items-center gap-3 text-destructive">
          <AlertCircle className="h-5 w-5" />
          <p>Unable to load group details.</p>
        </div>
      </AppShell>
    );
  }

  const groupNameInitial = group.name?.charAt(0)?.toUpperCase() || "G";

  return (
    <AppShell>
       <div className="max-w-4xl mx-auto p-4 font-sans bg-background min-h-screen">
        {/* Cover Image */}
        <div className="relative rounded-xl overflow-hidden shadow-md">
          <img src={group.cover} alt="Group cover" className="w-full h-48 object-cover" />
          <div className="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/60 to-transparent p-4 flex items-end gap-4">
            <div className="w-16 h-16 rounded-full border-2 border-background shadow-md overflow-hidden bg-background flex items-center justify-center text-xl font-semibold">
              {group.icon ? (
                <img src={group.icon} alt="Group avatar" className="w-full h-full object-cover" />
              ) : (
                <span>{groupNameInitial}</span>
              )}
            </div>
            <div className="text-white">
              <h1 className="text-2xl font-bold">{group.name}</h1>
              <p className="text-sm opacity-90">
                {fmtCount(group.members)} members · {posts.length} posts
              </p>
            </div>
          </div>
        </div>

        {/* Group Options & Description */}
        <div className="bg-surface rounded-xl shadow-sm p-4 mt-4 flex flex-wrap items-center justify-between gap-4">
          <div className="flex-1 min-w-0">
            <p className="text-muted-foreground text-sm">{group.description}</p>
          </div>
          <div className="flex items-center gap-2 flex-wrap">
            {group.membership === "none" && (
              <Button
                onClick={() => join.mutate()}
                disabled={join.isPending}
                className="inline-flex items-center gap-1 rounded-full"
              >
                {join.isPending ? <Loader2 size={16} className="animate-spin" /> : <Plus size={16} />}
                Join Group
              </Button>
            )}
            {group.membership === "member" && (
              <Button variant="secondary" onClick={() => leave.mutate()} disabled={leave.isPending}>
                {leave.isPending ? <Loader2 size={16} className="animate-spin" /> : null}
                Joined
              </Button>
            )}
            {group.membership === "owner" && <Button variant="outline">Owner</Button>}
            {(group.membership === "member" || group.membership === "owner") && (
              <Button
                onClick={() => goToGroupChat.mutate()}
                disabled={goToGroupChat.isPending}
                variant="outline"
                className="inline-flex items-center gap-1"
              >
                {goToGroupChat.isPending ? (
                  <Loader2 size={16} className="animate-spin" />
                ) : (
                  <MessageSquare size={16} />
                )}
                Group Chat
              </Button>
            )}
            {group.membership === "pending" && (
              <Button variant="outline" disabled>
                Request sent
              </Button>
            )}
            {group.membership === "invited" && (
              <Button onClick={() => join.mutate()} disabled={join.isPending}>
                {join.isPending ? <Loader2 size={16} className="animate-spin" /> : null}
                Accept invitation
              </Button>
            )}
            <button className="p-2 hover:bg-accent rounded-full transition-colors">
              <MoreHorizontal size={20} className="text-muted-foreground" />
            </button>
          </div>
        </div>

        {/* Tabs */}
        <div className="flex items-center border-b mt-4 bg-surface rounded-t-xl shadow-sm overflow-hidden">
          {tabs.map((tab) => {
            const Icon = tab.icon;
            return (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`flex items-center gap-2 px-6 py-3 text-sm font-medium transition-all relative ${
                  activeTab === tab.id ? "text-primary" : "text-muted-foreground hover:text-foreground"
                }`}
              >
                <Icon size={18} />
                {tab.label}
                {activeTab === tab.id && (
                  <span className="absolute bottom-0 left-0 right-0 h-0.5 bg-primary rounded-full" />
                )}
              </button>
            );
          })}
          <div className="ml-auto px-4">
            <button className="p-1.5 hover:bg-accent rounded-full transition-colors">
              <Search size={18} className="text-muted-foreground" />
            </button>
          </div>
        </div>

        {/* Tab Content */}
        <div className="bg-surface rounded-b-xl shadow-sm p-4 mt-0.5">
          {activeTab === "posts" && (
            <div className="space-y-4">
              {/* Create Post Form */}
              {canPost && (
                <div className="border rounded-lg p-4">
                  <textarea
                    value={newPostText}
                    onChange={(e) => setNewPostText(e.target.value)}
                    placeholder="What's on your mind?"
                    rows={3}
                    className="w-full resize-none border-0 outline-none text-sm placeholder:text-muted-foreground"
                  />
                  <div className="flex justify-end mt-2">
                    <Button
                      onClick={() => {
                        if (newPostText.trim()) createPost.mutate(newPostText.trim());
                      }}
                      disabled={!newPostText.trim() || createPost.isPending}
                      size="sm"
                    >
                      {createPost.isPending ? (
                        <Loader2 size={14} className="animate-spin mr-1" />
                      ) : null}
                      Post
                    </Button>
                  </div>
                </div>
              )}

              {!canViewPosts && (
                <div className="rounded-lg border border-dashed p-6 text-sm text-muted-foreground">
                  Join this group to see posts.
                </div>
              )}
              {canViewPosts && posts.length === 0 && (
                <div className="rounded-lg border border-dashed p-6 text-sm text-muted-foreground">
                  No posts in this group yet.
                </div>
              )}
              {canViewPosts &&
                posts.map((post) => {
                  const authorName = `${post.author?.firstName ?? ""} ${post.author?.lastName ?? ""}`.trim();
                  const displayName = authorName || "Member";
                  return (
                    <div key={post.id} className="border-b last:border-0 pb-4 last:pb-0">
                      <div className="flex items-center gap-2 text-sm">
                        {post.author?.avatar ? (
                          <img
                            src={post.author.avatar}
                            alt={displayName}
                            className="w-8 h-8 rounded-full object-cover"
                          />
                        ) : (
                          <div className="w-8 h-8 rounded-full bg-muted flex items-center justify-center text-muted-foreground font-semibold">
                            {displayName.charAt(0)}
                          </div>
                        )}
                        <span className="font-medium text-foreground">{displayName}</span>
                        <span className="text-muted-foreground">·</span>
                        <span className="text-muted-foreground">{new Date(post.createdAt).toLocaleString()}</span>
                      </div>
                      <p className="mt-2 text-foreground">{post.text}</p>

                      {/* Actions: Like & Comment */}
                      <div className="mt-3 flex items-center gap-4 text-sm">
                        <button
                          onClick={() => toggleLike.mutate(post.id)}
                          className={`flex items-center gap-1 transition-colors ${
                            post.liked ? "text-red-500" : "text-muted-foreground hover:text-red-500"
                          }`}
                        >
                          <Heart
                            size={16}
                            fill={post.liked ? "currentColor" : "none"}
                          />
                          {post.likes}
                        </button>
                        <button
                          onClick={() => toggleComments(post.id)}
                          className="flex items-center gap-1 text-muted-foreground hover:text-primary transition-colors"
                        >
                          <MessageCircle size={16} />
                          {post.comments}
                        </button>
                      </div>

                      {/* Comments Section */}
                      {expandedComments.has(post.id) && (
                        <CommentsSection
                          groupId={id}
                          postId={post.id}
                          commentInput={commentInputs[post.id] || ""}
                          onCommentInputChange={(val) =>
                            setCommentInputs((prev) => ({ ...prev, [post.id]: val }))
                          }
                          onAddComment={() => {
                            const content = (commentInputs[post.id] || "").trim();
                            if (content) addComment.mutate({ postId: post.id, content });
                          }}
                          isAdding={addComment.isPending}
                        />
                      )}
                    </div>
                  );
                })}
            </div>
          )}

          {activeTab === "members" && (
            <div className="space-y-3">
              {members.length === 0 && (
                <div className="rounded-lg border border-dashed p-6 text-sm text-muted-foreground">
                  No members found.
                </div>
              )}
              {members.map((member) => (
                <div
                  key={member.id}
                  className="flex items-center gap-3 p-2 hover:bg-accent rounded-lg transition-colors"
                >
                  <img
                    src={member.avatar}
                    alt={member.name ?? `${member.firstName ?? ""} ${member.lastName ?? ""}`.trim()}
                    className="w-10 h-10 rounded-full object-cover"
                  />
                  <div className="flex-1 min-w-0">
                    <p className="font-medium text-foreground">
                      {member.name ?? `${member.firstName ?? ""} ${member.lastName ?? ""}`.trim()}
                    </p>
                    <p className="text-sm text-muted-foreground">{member.role}</p>
                  </div>
                </div>
              ))}
            </div>
          )}

          {activeTab === "settings" && (
            <div className="space-y-4 text-muted-foreground">
              {group.membership === "owner" && (
                <div className="p-4 bg-muted rounded-lg">
                  <h3 className="font-medium text-foreground">Invite Members</h3>
                  <p className="text-sm mt-1">Search for users to invite to this group.</p>
                  <div className="mt-3 relative">
                    <Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
                    <input
                      value={searchQuery}
                      onChange={(e) => setSearchQuery(e.target.value)}
                      placeholder="Search users by name..."
                      className="w-full pl-9 pr-3 py-2 border rounded-lg text-sm outline-none focus:border-primary bg-background"
                    />
                  </div>
                  {searchQuery.length > 0 && (
                    <div className="mt-3 space-y-2 max-h-60 overflow-y-auto">
                      {searchResults.length === 0 && (
                        <p className="text-sm">No users found.</p>
                      )}
                      {searchResults.map((user) => {
                        const alreadyInvited = invitedUsers.has(user.id);
                        const isMember = members.some((m) => m.id === user.id);
                        return (
                          <div
                            key={user.id}
                            className="flex items-center gap-3 p-2 hover:bg-accent rounded-lg transition-colors"
                          >
                            <img
                              src={user.avatar}
                              alt={user.name}
                              className="w-8 h-8 rounded-full object-cover"
                            />
                            <span className="flex-1 text-sm font-medium text-foreground">{user.name}</span>
                            {isMember ? (
                              <span className="text-xs text-muted-foreground">Member</span>
                            ) : alreadyInvited ? (
                              <span className="text-xs text-green-600">Invited</span>
                            ) : (
                              <Button
                                size="sm"
                                onClick={() => sendInvite.mutate(user.id)}
                                disabled={sendInvite.isPending}
                              >
                                {sendInvite.isPending ? (
                                  <Loader2 size={14} className="animate-spin" />
                                ) : (
                                  "Invite"
                                )}
                              </Button>
                            )}
                          </div>
                        );
                      })}
                    </div>
                  )}
                </div>
              )}
              <div className="p-4 bg-muted rounded-lg">
                <h3 className="font-medium text-foreground">Group Settings</h3>
                <p className="text-sm mt-1">Manage group name, description, privacy, and more.</p>
                <button className="mt-3 px-4 py-2 bg-muted rounded-lg text-sm font-medium hover:bg-accent transition-colors">
                  Edit Settings
                </button>
              </div>
              <div className="p-4 bg-destructive/10 rounded-lg border border-destructive/30">
                <h3 className="font-medium text-destructive">Danger Zone</h3>
                <p className="text-sm text-destructive/90 mt-1">Delete this group permanently.</p>
                <button className="mt-3 px-4 py-2 bg-destructive text-destructive-foreground rounded-lg text-sm font-medium hover:bg-destructive/90 transition-colors">
                  Delete Group
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </AppShell>
  );
}

function CommentsSection({
  groupId,
  postId,
  commentInput,
  onCommentInputChange,
  onAddComment,
  isAdding,
}: {
  groupId: string;
  postId: string;
  commentInput: string;
  onCommentInputChange: (val: string) => void;
  onAddComment: () => void;
  isAdding: boolean;
}) {
  const { data: comments = [] } = useQuery({
    queryKey: ["group-comments", groupId, postId],
    queryFn: async () =>
      (await groupService.getComments(groupId, postId)) as unknown as GroupComment[],
  });

  return (
    <div className="mt-3 pl-4 border-l-2 space-y-3">
      {comments.map((comment) => {
        const authorName = `${comment.author?.firstName ?? ""} ${comment.author?.lastName ?? ""}`.trim();
        const displayName = authorName || "Member";
        return (
          <div key={comment.id} className="text-sm">
            <div className="flex items-center gap-2">
              {comment.author?.avatar ? (
                <img
                  src={comment.author.avatar}
                  alt={displayName}
                  className="w-6 h-6 rounded-full object-cover"
                />
              ) : (
                <div className="w-6 h-6 rounded-full bg-muted flex items-center justify-center text-muted-foreground font-semibold text-xs">
                  {displayName.charAt(0)}
                </div>
              )}
              <span className="font-medium text-foreground">{displayName}</span>
              <span className="text-muted-foreground">·</span>
              <span className="text-muted-foreground text-xs">
                {new Date(comment.createdAt).toLocaleString()}
              </span>
            </div>
            <p className="mt-1 text-muted-foreground ml-8">{comment.text}</p>
          </div>
        );
      })}
      <div className="flex items-center gap-2">
        <input
          value={commentInput}
          onChange={(e) => onCommentInputChange(e.target.value)}
          placeholder="Write a comment..."
          className="flex-1 border rounded-full px-3 py-1.5 text-sm outline-none focus:border-primary"
          onKeyDown={(e) => {
            if (e.key === "Enter" && commentInput.trim()) onAddComment();
          }}
        />
        <button
          onClick={onAddComment}
          disabled={!commentInput.trim() || isAdding}
          className="p-1.5 text-primary hover:text-primary/80 disabled:text-muted-foreground/40 transition-colors"
        >
          {isAdding ? (
            <Loader2 size={16} className="animate-spin" />
          ) : (
            <Send size={16} />
          )}
        </button>
      </div>
    </div>
  );
}
