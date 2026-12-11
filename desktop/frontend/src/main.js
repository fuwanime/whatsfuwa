import "@fontsource-variable/roboto-flex";
import { Events } from "@wailsio/runtime";
import { DesktopService } from "../bindings/github.com/fuwanime/whatsfuwa/desktop";

const $ = (id) => document.getElementById(id);
const ui = {
  chatList: $("chat-list"), chatListEmpty: $("chat-list-empty"), search: $("chat-search"), chatCount: $("chat-count"),
  statusText: $("status-text"), statusDot: $("connection-dot"), statusLabel: $("connection-label"),
  pairing: $("pairing-overlay"), pairingTitle: $("pairing-title"), pairingDetail: $("pairing-detail"), pairingQR: $("pairing-qr"), pairAgain: $("pair-again"),
  header: $("conversation-header"), title: $("conversation-title"), subtitle: $("conversation-subtitle"), avatar: $("conversation-avatar"),
  empty: $("empty-state"), messages: $("message-list"), composer: $("composer"), input: $("message-input"), send: $("send-button"),
  replyBar: $("reply-bar"), replySender: $("reply-sender"), replyPreview: $("reply-preview"),
  newChatDialog: $("new-chat-dialog"), newChatForm: $("new-chat-form"), newChatPhone: $("new-chat-phone"), newChatTitle: $("new-chat-title"),
  attachmentDialog: $("attachment-dialog"), attachmentForm: $("attachment-form"), attachmentPath: $("attachment-path"), attachmentCaption: $("attachment-caption"), sendAttachment: $("send-attachment"),
  outboxDialog: $("outbox-dialog"), outboxList: $("outbox-list"), retryOutbox: $("retry-outbox"),
  mediaDialog: $("media-dialog"), mediaTitle: $("media-title"), mediaPreview: $("media-preview"), mediaVideo: $("media-video"), mediaPath: $("media-path"), openMedia: $("open-media"),
  statusPage: $("status-page"), statusList: $("status-list"), statusEmpty: $("status-empty"), statusCount: $("status-count"), statusUnread: $("status-unread"),
  statusComposer: $("status-composer-dialog"), statusCaption: $("status-caption"), statusMediaPath: $("status-media-path"), statusSendText: $("status-send-text"), statusSendMedia: $("status-send-media"),
  statusViewer: $("status-viewer-dialog"), statusViewerName: $("status-viewer-name"), statusViewerTime: $("status-viewer-time"), statusViewerAvatar: $("status-viewer-avatar"),
  statusViewerMedia: $("status-viewer-media"), statusViewerImage: $("status-viewer-image"), statusViewerVideo: $("status-viewer-video"), statusViewerAudio: $("status-viewer-audio"), statusLoading: $("status-loading"), statusViewerText: $("status-viewer-text"),
  statusProgress: $("status-progress"), statusPosition: $("status-position"), statusPrev: $("status-prev"), statusNext: $("status-next"),
  settingsPage: $("settings-page"), settingsTabs: $("settings-tabs"), privacyList: $("privacy-list"), groupsList: $("groups-list"), groupsEmpty: $("groups-empty"), communitiesList: $("communities-list"), communitiesEmpty: $("communities-empty"),
  profileAvatar: $("profile-avatar"), profileName: $("profile-name"), profilePhone: $("profile-phone"), profileAbout: $("profile-about"), profilePlatform: $("profile-platform"), profileQRCode: $("profile-qr-code"),
  createGroupDialog: $("create-group-dialog"), createGroupForm: $("create-group-form"), createGroupName: $("create-group-name"), createGroupParticipants: $("create-group-participants"), createGroupParent: $("create-group-parent"), createGroupParentField: $("create-group-parent-field"), createGroupTitle: $("create-group-title"), createGroupDescription: $("create-group-description"), createGroupHelp: $("create-group-help"), createGroupSubmit: $("create-group-submit"),
  joinGroupDialog: $("join-group-dialog"), joinGroupForm: $("join-group-form"), joinGroupLink: $("join-group-link"),
  groupDialog: $("group-settings-dialog"), groupAvatar: $("group-settings-avatar"), groupName: $("group-settings-name"), groupTopic: $("group-settings-topic"), groupBadges: $("group-settings-badges"), groupNameInput: $("group-name-input"), groupTopicInput: $("group-topic-input"),
  groupParticipants: $("group-participants"), groupParticipantCount: $("group-participant-count"), groupInviteCode: $("group-invite-code"), groupPhotoChange: $("group-photo-change"), groupPhotoCopy: $("group-photo-copy"), groupCommunityCard: $("group-community-card"), groupCommunityCopy: $("group-community-copy"), groupLeave: $("group-leave"),
  groupSettingEphemeral: $("group-setting-ephemeral"), groupRequestsCard: $("group-requests-card"), groupJoinRequests: $("group-join-requests"), groupRequestCount: $("group-request-count"),
  groupInfoButton: $("group-info-button"),
  contactDialog: $("contact-dialog"), contactAvatar: $("contact-avatar"), contactName: $("contact-name"), contactPhone: $("contact-phone"), contactAbout: $("contact-about"), contactChips: $("contact-chips"),
  toast: $("toast"),
};

let chats = [];
let selectedJID = "";
let replyTarget = null;
let activeMedia = null;
let currentStatus = { state: "starting", detail: "Menyiapkan WhatsApp…", paired: false, qr: "" };
let messageRequest = 0;
let refreshTimer = null;
let statusRefreshTimer = null;
let toastTimer = null;
let sending = false;
let statuses = [];
let activeStatusGroup = null;
let activeStatusIndex = 0;
let statusViewerRequest = 0;
const inlineMediaCache = new Map();
const statusMediaCache = new Map();
const avatarCache = new Map();
const avatarPending = new Map();
let inlineObserver = null;
let chatAvatarObserver = null;
let managementAvatarObserver = null;
const AVATAR_MISSING_TTL = 10 * 60 * 1000;
let activeSettingsTab = "profile";
let settingsLoaded = { profile: false, privacy: false, groups: false, communities: false };
let profileState = null;
let privacyState = null;
let groupsState = [];
let communitiesState = [];
let groupSettings = null;
let groupRequest = 0;
let joinRequestsRequest = 0;
let contactRequest = 0;
let contactProfile = null;
let groupInviteLink = "";
const groupInviteCache = new Map();
const GROUP_INVITE_TTL = 5 * 60 * 1000;
let createGroupMode = "group";
let createGroupParent = "";
let settingsRefreshTimer = null;

const privacySpec = [
  { key: "groupadd", label: "Siapa yang bisa menambahkan ke grup", help: "Batasi orang yang dapat memasukkan kamu ke grup.", options: [["all", "Semua orang"], ["contacts", "Kontak saya"]] },
  { key: "lastseen", label: "Terakhir dilihat", help: "Siapa yang bisa melihat waktu terakhir kamu online.", options: [["all", "Semua orang"], ["contacts", "Kontak saya"], ["contact_blacklist", "Kontak kecuali…"], ["nobody", "Tidak ada"]] },
  { key: "status", label: "Status", help: "Siapa yang bisa melihat pembaruan status kamu.", options: [["all", "Semua orang"], ["contacts", "Kontak saya"], ["contact_blacklist", "Kontak kecuali…"], ["nobody", "Tidak ada"]] },
  { key: "profile", label: "Foto profil", help: "Siapa yang bisa melihat foto profil kamu.", options: [["all", "Semua orang"], ["contacts", "Kontak saya"], ["contact_blacklist", "Kontak kecuali…"], ["nobody", "Tidak ada"]] },
  { key: "readreceipts", label: "Laporan dibaca", help: "Jika dimatikan, centang biru juga tidak akan kamu lihat.", options: [["all", "Semua orang"], ["none", "Tidak ada"]] },
  { key: "online", label: "Online", help: "Siapa yang bisa melihat saat kamu sedang online.", options: [["all", "Semua orang"], ["match_last_seen", "Sama seperti terakhir dilihat"]] },
  { key: "calladd", label: "Tambahkan ke panggilan", help: "Siapa yang bisa menambahkan kamu ke panggilan grup.", options: [["all", "Semua orang"], ["contacts", "Kontak saya"]] },
  { key: "messages", label: "Pesan", help: "Siapa yang bisa mengirim pesan langsung kepadamu.", options: [["all", "Semua orang"], ["contacts", "Kontak saya"]] },
  { key: "defense", label: "Mode pertahanan", help: "Blokir pesan dari pengirim yang tidak dikenal.", options: [["on", "Aktif"], ["off", "Nonaktif"]] },
  { key: "stickers", label: "Stiker", help: "Siapa yang bisa mengirim stiker kepadamu.", options: [["all", "Semua orang"], ["contacts", "Kontak saya"]] },
];

function closeStatusView() {
  document.body.classList.remove("status-view");
  ui.statusPage.hidden = true;
  $("status-destination").classList.remove("active");
  $("chats-destination").classList.add("active");
}

function showToast(message, error = false) {
  clearTimeout(toastTimer);
  ui.toast.textContent = message;
  ui.toast.classList.toggle("error", error);
  ui.toast.classList.add("visible");
  toastTimer = setTimeout(() => ui.toast.classList.remove("visible"), error ? 6500 : 3500);
}

function errorText(error) {
  if (!error) return "Operasi gagal";
  return error.message || String(error);
}

function initials(title) {
  return (title || "?").trim().split(/\s+/).slice(0, 2).map((part) => part[0] || "").join("") || "?";
}

function icon(name) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("class", "icon");
  svg.setAttribute("aria-hidden", "true");
  const use = document.createElementNS("http://www.w3.org/2000/svg", "use");
  use.setAttribute("href", `#i-${name}`);
  svg.append(use);
  return svg;
}

function applyAvatar(element, title) {
  element.classList.remove("has-image");
  element.textContent = initials(title);
  element.classList.remove("tone-1", "tone-2", "tone-3", "tone-4");
  const hash = Array.from(title || "").reduce((total, character) => (total * 31 + character.codePointAt(0)) >>> 0, 0);
  const tone = hash % 5;
  if (tone > 0) element.classList.add(`tone-${tone}`);
}

function applyAvatarImage(element, dataURL, title) {
  const image = document.createElement("img");
  image.src = dataURL;
  image.alt = "";
  image.decoding = "async";
  element.replaceChildren(image);
  element.classList.add("has-image");
  element.setAttribute("aria-label", `Foto profil ${title}`);
}

function cachedAvatar(jid) {
  const cached = avatarCache.get(jid);
  if (!cached) return null;
  if (cached.expiresAt && cached.expiresAt < Date.now()) {
    avatarCache.delete(jid);
    return null;
  }
  return cached.url;
}

function loadAvatar(element, jid, title) {
  if (!element || !jid) return;
  element.dataset.avatarJid = jid;
  const cached = cachedAvatar(jid);
  if (cached !== null) {
    if (cached) applyAvatarImage(element, cached, title);
    return;
  }
  let pending = avatarPending.get(jid);
  if (!pending) {
    pending = DesktopService.Avatar(jid)
      .then((url) => {
        if (url) avatarCache.set(jid, { url });
        else avatarCache.set(jid, { url: "", expiresAt: Date.now() + AVATAR_MISSING_TTL });
        return url || "";
      })
      .catch(() => {
        avatarCache.set(jid, { url: "", expiresAt: Date.now() + AVATAR_MISSING_TTL });
        return "";
      })
      .finally(() => avatarPending.delete(jid));
    avatarPending.set(jid, pending);
  }
  pending.then((url) => {
    if (!url || element.dataset.avatarJid !== jid) return;
    applyAvatarImage(element, url, title);
  });
}

function observeChatAvatars() {
  if (chatAvatarObserver) chatAvatarObserver.disconnect();
  chatAvatarObserver = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue;
      chatAvatarObserver.unobserve(entry.target);
      loadAvatar(entry.target, entry.target.dataset.avatarJid, entry.target.dataset.avatarTitle);
    }
  }, { root: ui.chatList, rootMargin: "140px 0px" });
  for (const avatar of ui.chatList.querySelectorAll(".avatar[data-avatar-jid]")) chatAvatarObserver.observe(avatar);
}

function formatTime(seconds) {
  if (!seconds) return "";
  return new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit" }).format(new Date(seconds * 1000));
}

function formatDay(seconds) {
  const date = new Date(seconds * 1000);
  const today = new Date();
  const yesterday = new Date(today);
  yesterday.setDate(today.getDate() - 1);
  const key = date.toDateString();
  if (key === today.toDateString()) return "Hari ini";
  if (key === yesterday.toDateString()) return "Kemarin";
  return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric" }).format(date);
}

function formatStatusAge(seconds) {
  if (!seconds) return "";
  const minutes = Math.max(0, Math.floor((Date.now() / 1000 - seconds) / 60));
  if (minutes < 1) return "baru saja";
  if (minutes < 60) return `${minutes} mnt lalu`;
  return `${Math.floor(minutes / 60)} jam lalu`;
}

function groupedStatuses() {
  const groups = new Map();
  for (const status of statuses) {
    const key = status.sender || status.senderName || status.id;
    if (!groups.has(key)) groups.set(key, { sender: status.sender, name: status.senderName || status.sender, statuses: [] });
    groups.get(key).statuses.push(status);
  }
  for (const group of groups.values()) group.statuses.sort((left, right) => left.timestamp - right.timestamp);
  return [...groups.values()].sort((left, right) => right.statuses.at(-1).timestamp - left.statuses.at(-1).timestamp);
}

function updateStatusBadge() {
  const unseen = statuses.filter((status) => !status.viewed).length;
  ui.statusUnread.hidden = unseen === 0;
  ui.statusUnread.textContent = unseen > 9 ? "9+" : String(unseen);
  $("status-destination").setAttribute("aria-label", unseen ? `Buka status, ${unseen} belum dilihat` : "Buka status");
}

function renderStatusList() {
  const groups = groupedStatuses();
  ui.statusList.replaceChildren();
  ui.statusCount.textContent = String(statuses.length);
  ui.statusEmpty.hidden = groups.length > 0;
  updateStatusBadge();
  for (const group of groups) {
    const latest = group.statuses.at(-1);
    const unseen = group.statuses.filter((status) => !status.viewed).length;
    const card = createElement("button", "status-card");
    card.type = "button";
    card.setAttribute("role", "listitem");
    card.setAttribute("aria-label", `${group.name}, ${group.statuses.length} status, ${unseen} belum dilihat`);
    const ring = createElement("div", `status-card-ring${unseen ? " unseen" : ""}`);
    const avatar = createElement("div", "avatar");
    applyAvatar(avatar, group.name);
    loadAvatar(avatar, group.sender, group.name);
    ring.append(avatar);
    const copy = createElement("div", "status-card-copy");
    copy.append(createElement("strong", "", group.name), createElement("p", "", latest.text || mediaLabel(latest.mediaType)));
    const meta = createElement("div", "status-card-meta");
    meta.append(createElement("span", "", formatStatusAge(latest.timestamp)));
    if (group.statuses.length > 1) meta.append(createElement("span", "status-card-count", String(group.statuses.length)));
    card.append(ring, copy, meta);
    card.addEventListener("click", () => openStatusGroup(group));
    ui.statusList.append(card);
  }
}

async function loadStatuses(showErrors = true) {
  try {
    statuses = await DesktopService.Statuses();
    renderStatusList();
  } catch (error) {
    if (showErrors) showToast(errorText(error), true);
  }
}

function scheduleStatusRefresh() {
  clearTimeout(statusRefreshTimer);
  statusRefreshTimer = setTimeout(() => loadStatuses(false), 160);
}

function openStatusView() {
  closeSettingsView();
  document.body.classList.remove("chat-open");
  document.body.classList.add("status-view");
  ui.statusPage.hidden = false;
  setActiveDestination("status");
  loadStatuses();
}

function openStatusComposer() {
  ui.statusCaption.value = "";
  ui.statusMediaPath.value = "";
  ui.statusSendMedia.disabled = true;
  ui.statusComposer.showModal();
  ui.statusCaption.focus();
}

function updateStatus(status) {
  currentStatus = { ...currentStatus, ...(status || {}) };
  const state = currentStatus.state || "starting";
  const detail = currentStatus.detail || "Menyiapkan WhatsApp…";
  const failed = state === "error" || state === "logged_out";
  ui.statusText.textContent = detail;
  ui.statusLabel.textContent = detail;
  ui.statusDot.className = `connection-dot ${state === "online" ? "online" : failed ? "error" : ""}`;
  ui.pairingDetail.textContent = detail;
  ui.pairingTitle.textContent = failed ? "Sesi perlu diperbarui" : "Hubungkan WhatsApp";
  ui.pairAgain.hidden = !failed;
  ui.pairingQR.hidden = !currentStatus.qr;
  if (currentStatus.qr) ui.pairingQR.src = currentStatus.qr;
  ui.pairing.hidden = !(state === "pairing" || (!currentStatus.paired && state !== "online"));
  if (selectedJID) ui.subtitle.textContent = detail;
}

// Settings, profile, privacy, groups, and communities.
const privacyProps = {
  groupadd: "groupAdd", lastseen: "lastSeen", status: "status", profile: "profile", readreceipts: "readReceipts",
  online: "online", calladd: "callAdd", messages: "messages", defense: "defense", stickers: "stickers",
};

function isGroupJID(jid) {
  return typeof jid === "string" && jid.endsWith("@g.us");
}

function isUserJID(jid) {
  return typeof jid === "string" && (jid.endsWith("@s.whatsapp.net") || jid.endsWith("@lid"));
}

function setActiveDestination(destination) {
  for (const id of ["chats-destination", "status-destination", "settings-destination"]) $(id).classList.toggle("active", id === `${destination}-destination`);
}

function closeSettingsView() {
  document.body.classList.remove("settings-view");
  ui.settingsPage.hidden = true;
}

async function openSettingsView(tab = "profile") {
  closeStatusView();
  document.body.classList.remove("chat-open");
  document.body.classList.add("settings-view");
  ui.settingsPage.hidden = false;
  setActiveDestination("settings");
  switchSettingsTab(tab);
}

async function switchSettingsTab(tab) {
  activeSettingsTab = tab;
  for (const button of ui.settingsTabs.querySelectorAll("[data-settings-tab]")) {
    const active = button.dataset.settingsTab === tab;
    button.classList.toggle("active", active);
    button.setAttribute("aria-selected", active ? "true" : "false");
  }
  for (const panel of document.querySelectorAll(".settings-panel")) {
    const active = panel.id === `settings-panel-${tab}`;
    panel.classList.toggle("active", active);
    panel.hidden = !active;
  }
  await refreshSettingsTab(tab, false);
}

async function refreshSettingsTab(tab = activeSettingsTab, force = true) {
  if (tab === "profile") await loadProfile(force);
  else if (tab === "privacy") await loadPrivacy(force);
  else if (tab === "groups") await loadGroups(force);
  else if (tab === "communities") await loadCommunities(force);
}

function showManagementLoading(container, message) {
  container.replaceChildren(createElement("p", "management-loading", message));
}

async function loadProfile(force = false) {
  if (!force && settingsLoaded.profile && profileState) return;
  try {
    profileState = await DesktopService.Profile();
    settingsLoaded.profile = true;
    renderProfile();
  } catch (error) {
    showToast(errorText(error), true);
  }
}

function renderProfile() {
  const profile = profileState || {};
  const name = profile.pushName || (profile.phone ? `+${profile.phone}` : "Belum terhubung");
  ui.profileName.textContent = name;
  ui.profilePhone.textContent = profile.phone ? `+${profile.phone}` : (profile.paired ? "Nomor tersembunyi" : "Pairing belum selesai");
  ui.profileAbout.textContent = profile.about || "";
  applyAvatar(ui.profileAvatar, name);
  if (profile.jid) loadAvatar(ui.profileAvatar, profile.jid, name);
  const platform = [profile.platform, profile.businessName].filter(Boolean).join(" · ");
  ui.profilePlatform.textContent = platform;
  ui.profilePlatform.hidden = !platform;
}

function openProfileAboutEditor() {
  const profile = profileState || {};
  $("profile-about-input").value = profile.about || "";
  $("profile-about-form").hidden = false;
  ui.profileAbout.hidden = true;
  $("profile-about-input").focus();
}

function closeProfileAboutEditor() {
  $("profile-about-form").hidden = true;
  ui.profileAbout.hidden = false;
}

async function saveProfileAbout(event) {
  event.preventDefault();
  const text = $("profile-about-input").value.trim();
  const submit = event.submitter;
  if (submit) submit.disabled = true;
  try {
    await DesktopService.SetAbout(text);
    profileState = { ...(profileState || {}), about: text };
    renderProfile();
    closeProfileAboutEditor();
    showToast("About diperbarui");
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    if (submit) submit.disabled = false;
  }
}

async function loadContactQRCode(reset = false) {
  const button = reset ? $("profile-qr-reset") : $("profile-qr-load");
  button.disabled = true;
  ui.profileQRCode.textContent = "Memuat kode…";
  try {
    const code = await DesktopService.ContactQRLink(reset);
    ui.profileQRCode.textContent = code || "Kode tidak tersedia";
    ui.profileQRCode.dataset.code = code || "";
    showToast(reset ? "Kode kontak lama direset" : "Kode kontak dimuat");
  } catch (error) {
    ui.profileQRCode.textContent = "Kode tidak tersedia";
    showToast(errorText(error), true);
  } finally {
    button.disabled = false;
  }
}

async function loadPrivacy(force = false) {
  if (!force && settingsLoaded.privacy && privacyState) return;
  if (!privacyState) showManagementLoading(ui.privacyList, "Memuat pengaturan privasi…");
  try {
    privacyState = await DesktopService.PrivacySettings();
    settingsLoaded.privacy = true;
    renderPrivacy();
  } catch (error) {
    showToast(errorText(error), true);
  }
}

function renderPrivacy() {
  ui.privacyList.replaceChildren();
  for (const spec of privacySpec) {
    const row = createElement("div", "privacy-row");
    const copy = createElement("div");
    copy.append(createElement("strong", "", spec.label), createElement("small", "", spec.help));
    const select = createElement("select");
    const current = privacyState?.[privacyProps[spec.key]] || "";
    let matched = false;
    for (const [value, label] of spec.options) {
      const option = createElement("option", "", label);
      option.value = value;
      option.selected = value === current;
      matched ||= option.selected;
      select.append(option);
    }
    if (!matched && current) {
      const option = createElement("option", "", current);
      option.value = current;
      option.selected = true;
      select.prepend(option);
    }
    select.setAttribute("aria-label", spec.label);
    select.addEventListener("change", () => savePrivacySetting(spec, select));
    row.append(copy, select);
    ui.privacyList.append(row);
  }
}

async function savePrivacySetting(spec, select) {
  const previous = privacyState?.[privacyProps[spec.key]] || "";
  const value = select.value;
  select.disabled = true;
  try {
    privacyState = await DesktopService.UpdatePrivacySetting(spec.key, value);
    renderPrivacy();
    showToast(`${spec.label} diperbarui`);
  } catch (error) {
    select.value = previous;
    showToast(errorText(error), true);
  } finally {
    select.disabled = false;
  }
}

async function loadGroups(force = false) {
  if (!force && settingsLoaded.groups) return;
  if (groupsState.length === 0) showManagementLoading(ui.groupsList, "Memuat grup…");
  try {
    groupsState = await DesktopService.Groups();
    settingsLoaded.groups = true;
    renderGroups();
  } catch (error) {
    showToast(errorText(error), true);
    showManagementLoading(ui.groupsList, "Gagal memuat grup.");
  }
}

function roleBadge(role) {
  const labels = { owner: "Pemilik", admin: "Admin", member: "" };
  if (!labels[role]) return null;
  return createElement("span", "role-badge", labels[role]);
}

function renderGroups() {
  ui.groupsList.replaceChildren();
  ui.groupsEmpty.hidden = groupsState.length > 0;
  const fragment = document.createDocumentFragment();
  for (const group of groupsState) {
    const button = createElement("button", "management-item");
    button.type = "button";
    const avatar = createElement("div", "avatar management-avatar");
    applyAvatar(avatar, group.name);
    avatar.dataset.avatarJid = group.jid;
    avatar.dataset.avatarTitle = group.name;
    const copy = createElement("div", "management-copy");
    copy.append(createElement("strong", "", group.name || "Grup tanpa nama"));
    const details = [`${group.participantCount} anggota`];
    if (group.isCommunity) details.push("Komunitas");
    else if (group.isCommunityAnnounce) details.push("Pengumuman");
    copy.append(createElement("p", "", details.join(" · ")));
    const meta = createElement("div", "management-meta");
    const badge = roleBadge(group.isSuperAdmin ? "owner" : group.isAdmin ? "admin" : "");
    if (badge) meta.append(badge);
    if (group.isCommunityAnnounce) meta.append(createElement("span", "community-badge", "Anak komunitas"));
    button.append(avatar, copy, meta);
    button.addEventListener("click", () => openGroupSettings(group.jid));
    fragment.append(button);
  }
  ui.groupsList.append(fragment);
  observeManagementAvatars();
}

async function loadCommunities(force = false) {
  if (!force && settingsLoaded.communities) return;
  if (communitiesState.length === 0) showManagementLoading(ui.communitiesList, "Memuat komunitas…");
  try {
    communitiesState = await DesktopService.Communities();
    settingsLoaded.communities = true;
    renderCommunities();
  } catch (error) {
    showToast(errorText(error), true);
    showManagementLoading(ui.communitiesList, "Gagal memuat komunitas.");
  }
}

function renderCommunities() {
  ui.communitiesList.replaceChildren();
  ui.communitiesEmpty.hidden = communitiesState.length > 0;
  for (const community of communitiesState) {
    const card = createElement("article", "community-card");
    const header = document.createElement("header");
    const avatar = createElement("div", "avatar management-avatar");
    applyAvatar(avatar, community.name);
    avatar.dataset.avatarJid = community.jid;
    avatar.dataset.avatarTitle = community.name;
    const copy = createElement("div", "management-copy");
    copy.append(createElement("strong", "", community.name || "Komunitas"));
    const groupCount = `${community.groups?.length || 0} grup terhubung`;
    copy.append(createElement("p", "", community.warning || groupCount));
    const meta = createElement("div", "management-meta");
    const badge = roleBadge(community.isSuperAdmin ? "owner" : community.isAdmin ? "admin" : "");
    if (badge) meta.append(badge);
    meta.append(createElement("span", "community-badge", "Komunitas"));
    header.append(avatar, copy, meta);
    header.addEventListener("click", () => openGroupSettings(community.jid));
    card.append(header);
    if (community.groups?.length) {
      const list = createElement("div", "community-group-list");
      for (const group of community.groups) {
        const button = createElement("button", "community-group");
        button.type = "button";
        button.append(icon(group.isCommunityAnnounce ? "megaphone" : "users"), createElement("span", "", group.name || "Grup"));
        button.addEventListener("click", () => openGroupSettings(group.jid));
        list.append(button);
      }
      card.append(list);
    }
    const actions = createElement("div", "community-actions");
    const create = createElement("button", "text-button");
    create.type = "button";
    create.append(icon("plus"), document.createTextNode("Grup di komunitas"));
    create.addEventListener("click", () => openCreateGroup("community-group", community.jid, community.name));
    actions.append(create);
    card.append(actions);
    ui.communitiesList.append(card);
  }
  observeManagementAvatars();
}

function observeManagementAvatars() {
  if (!("IntersectionObserver" in window)) {
    for (const avatar of document.querySelectorAll(".management-avatar[data-avatar-jid]")) loadAvatar(avatar, avatar.dataset.avatarJid, avatar.dataset.avatarTitle);
    return;
  }
  if (managementAvatarObserver) managementAvatarObserver.disconnect();
  managementAvatarObserver = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue;
      const avatar = entry.target;
      managementAvatarObserver.unobserve(avatar);
      loadAvatar(avatar, avatar.dataset.avatarJid, avatar.dataset.avatarTitle);
    }
  }, { root: null, rootMargin: "120px" });
  for (const avatar of document.querySelectorAll(".management-avatar[data-avatar-jid]")) managementAvatarObserver.observe(avatar);
}

function fillCreateGroupParents() {
  ui.createGroupParent.replaceChildren();
  const none = createElement("option", "", "Tanpa komunitas");
  none.value = "";
  ui.createGroupParent.append(none);
  for (const community of communitiesState) {
    const option = createElement("option", "", community.name);
    option.value = community.jid;
    ui.createGroupParent.append(option);
  }
}

async function openCreateGroup(mode = "group", parent = "", parentName = "") {
  createGroupMode = mode;
  createGroupParent = parent;
  ui.createGroupForm.reset();
  if (mode === "group" && communitiesState.length === 0) {
    try { communitiesState = await DesktopService.Communities(); settingsLoaded.communities = true; } catch { /* optional parent list */ }
  }
  fillCreateGroupParents();
  ui.createGroupParentField.hidden = mode === "community";
  ui.createGroupParent.disabled = mode === "community-group";
  if (mode === "community-group" && parent) {
    const option = createElement("option", "", parentName || "Komunitas terpilih");
    option.value = parent;
    option.selected = true;
    ui.createGroupParent.replaceChildren(option);
  } else {
    ui.createGroupParent.value = "";
  }
  const config = {
    group: ["Grup baru", "Buat ruang obrolan dengan beberapa anggota.", "Buat grup", "Grup akan muncul di daftar chat setelah dibuat."],
    community: ["Komunitas baru", "Kumpulkan beberapa grup di bawah satu komunitas.", "Buat komunitas", "Komunitas dibuat dengan grup pengumuman utama."],
    "community-group": ["Grup di komunitas", "Tambahkan grup baru ke komunitas terpilih.", "Buat grup", "Grup akan terhubung ke komunitas ini."],
  }[mode];
  ui.createGroupTitle.textContent = config[0];
  ui.createGroupDescription.textContent = config[1];
  ui.createGroupSubmit.textContent = config[2];
  ui.createGroupHelp.textContent = config[3];
  $("create-group-icon").querySelector("use").setAttribute("href", mode === "community" ? "#i-community" : "#i-users");
  ui.createGroupDialog.showModal();
  ui.createGroupName.focus();
}

async function submitCreateGroup(event) {
  event.preventDefault();
  const name = ui.createGroupName.value.trim();
  const participants = ui.createGroupParticipants.value.split(/[\s,;]+/).map((value) => value.trim()).filter(Boolean);
  if (!name) return;
  ui.createGroupSubmit.disabled = true;
  try {
    let jid;
    const selectedParent = ui.createGroupParent.value || createGroupParent;
    if (createGroupMode === "community") jid = await DesktopService.CreateCommunity(name, participants);
    else if (createGroupMode === "community-group") jid = await DesktopService.CreateCommunityGroup(createGroupParent, name, participants);
    else if (selectedParent) jid = await DesktopService.CreateCommunityGroup(selectedParent, name, participants);
    else jid = await DesktopService.CreateGroup(name, participants);
    ui.createGroupDialog.close();
    settingsLoaded.groups = false;
    settingsLoaded.communities = false;
    await refreshChats();
    const targetTab = createGroupMode === "community" ? "communities" : "groups";
    await switchSettingsTab(targetTab);
    await refreshSettingsTab(targetTab, true);
    showToast(createGroupMode === "community" ? "Komunitas dibuat" : "Grup dibuat");
    if (jid && createGroupMode !== "community") openGroupSettings(jid);
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    ui.createGroupSubmit.disabled = false;
  }
}

async function submitJoinGroup(event) {
  event.preventDefault();
  const link = ui.joinGroupLink.value.trim();
  if (!link) return;
  const submit = event.submitter;
  if (submit) submit.disabled = true;
  try {
    const jid = await DesktopService.JoinGroup(link);
    ui.joinGroupDialog.close();
    settingsLoaded.groups = false;
    settingsLoaded.communities = false;
    await refreshChats();
    await switchSettingsTab("groups");
    await refreshSettingsTab("groups", true);
    showToast("Berhasil bergabung ke grup");
    if (jid) openGroupSettings(jid);
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    if (submit) submit.disabled = false;
  }
}

function normalizedJID(jid) {
  return String(jid || "").split("@")[0].split(":")[0];
}

function isSelfParticipant(participant) {
  if (!profileState) return false;
  if (profileState.jid && normalizedJID(profileState.jid) === normalizedJID(participant.jid)) return true;
  return Boolean(profileState.phone && participant.phoneNumber && normalizedJID(profileState.phone) === normalizedJID(participant.phoneNumber));
}

async function openContactProfile(jid) {
  const request = ++contactRequest;
  const chat = chats.find((item) => item.jid === jid);
  contactProfile = null;
  ui.contactName.textContent = chat?.title || jid;
  ui.contactPhone.textContent = jid.split("@")[0];
  ui.contactAbout.textContent = "Memuat profil…";
  ui.contactChips.replaceChildren();
  applyAvatar(ui.contactAvatar, chat?.title || jid);
  loadAvatar(ui.contactAvatar, jid, chat?.title || jid);
  if (!ui.contactDialog.open) ui.contactDialog.showModal();
  try {
    const profile = await DesktopService.ContactProfile(jid);
    if (request !== contactRequest) return;
    contactProfile = profile;
    renderContactProfile(profile);
  } catch (error) {
    if (request !== contactRequest) return;
    ui.contactAbout.textContent = errorText(error);
  }
}

function renderContactProfile(profile) {
  const name = profile.name || profile.pushName || profile.phone || "Kontak";
  ui.contactName.textContent = name;
  ui.contactPhone.textContent = profile.phone ? `+${profile.phone}` : profile.jid;
  ui.contactAbout.textContent = profile.about || "Belum ada about.";
  applyAvatar(ui.contactAvatar, name);
  loadAvatar(ui.contactAvatar, profile.jid, name);
  ui.contactChips.replaceChildren();
  if (profile.username) ui.contactChips.append(createElement("span", "contact-chip", `@${profile.username}`));
  if (profile.business) ui.contactChips.append(createElement("span", "contact-chip", profile.business));
  if (profile.pushName && profile.pushName !== name) ui.contactChips.append(createElement("span", "contact-chip", profile.pushName));
}


async function openGroupSettings(jid, preserveScroll = false) {
  const request = ++groupRequest;
  groupInviteLink = "";
  if (!ui.groupDialog.open) ui.groupDialog.showModal();
  const previousScroll = preserveScroll ? ui.groupDialog.querySelector(".group-settings-scroll")?.scrollTop : 0;
  ui.groupName.textContent = "Memuat grup…";
  ui.groupTopic.textContent = jid;
  ui.groupBadges.replaceChildren();
  ui.groupParticipants.replaceChildren(createElement("p", "management-loading", "Memuat anggota…"));
  ui.groupInviteCode.textContent = "Memuat link…";
  try {
    const info = await DesktopService.GroupDetails(jid);
    if (request !== groupRequest) return;
    groupSettings = info;
    renderGroupSettings(info);
    const scroll = ui.groupDialog.querySelector(".group-settings-scroll");
    if (scroll) scroll.scrollTop = previousScroll;
  } catch (error) {
    if (request !== groupRequest) return;
    ui.groupDialog.close();
    showToast(errorText(error), true);
  }
}

function renderGroupSettings(info) {
  ui.groupName.textContent = info.name || "Grup tanpa nama";
  ui.groupTopic.textContent = info.topic || (info.isCommunity ? "Komunitas WhatsApp" : "Belum ada deskripsi");
  applyAvatar(ui.groupAvatar, info.name || "Grup");
  loadAvatar(ui.groupAvatar, info.jid, info.name || "Grup");
  ui.groupNameInput.value = info.name || "";
  ui.groupTopicInput.value = info.topic || "";
  ui.groupNameInput.disabled = !info.isAdmin;
  ui.groupTopicInput.disabled = !info.isAdmin;
  $("group-info-save").disabled = !info.isAdmin;
  ui.groupPhotoChange.disabled = !info.isAdmin;
  ui.groupPhotoCopy.textContent = info.isAdmin ? "JPG, PNG, atau WebP maksimal 8 MiB." : "Hanya admin yang dapat mengubah foto grup.";
  ui.groupBadges.replaceChildren();
  const badges = [];
  if (info.isCommunity) badges.push(["Komunitas", "community-badge"]);
  if (info.isCommunityAnnounce) badges.push(["Grup pengumuman", "community-badge"]);
  if (info.isSuperAdmin) badges.push(["Pemilik", "role-badge"]);
  else if (info.isAdmin) badges.push(["Admin", "role-badge"]);
  if (info.isLocked) badges.push(["Info terkunci", "community-badge"]);
  if (info.isAnnounce && !info.isCommunityAnnounce) badges.push(["Mode pengumuman", "community-badge"]);
  for (const [label, className] of badges) ui.groupBadges.append(createElement("span", className, label));
  const controls = {
    "group-setting-locked": info.isLocked,
    "group-setting-announce": info.isAnnounce,
    "group-setting-approval": info.joinApproval,
    "group-setting-member-add": info.memberAddMode === "all_member_add",
  };
  for (const [id, checked] of Object.entries(controls)) {
    const input = $(id);
    input.checked = Boolean(checked);
    input.disabled = !info.isAdmin;
  }
  const ephemeralValue = String(info.ephemeralSeconds || 0);
  if (![...ui.groupSettingEphemeral.options].some((option) => option.value === ephemeralValue)) {
    const option = createElement("option", "", `${Math.round((info.ephemeralSeconds || 0) / 3600)} jam`);
    option.value = ephemeralValue;
    ui.groupSettingEphemeral.append(option);
  }
  ui.groupSettingEphemeral.value = ephemeralValue;
  ui.groupSettingEphemeral.disabled = !info.isAdmin;
  ui.groupRequestsCard.hidden = !(info.isAdmin && info.joinApproval);
  if (info.isAdmin && info.joinApproval) loadGroupJoinRequests(info.jid);
  else ui.groupJoinRequests.replaceChildren();
  $("group-participant-add").hidden = !info.isAdmin;
  renderGroupParticipants(info);
  ui.groupCommunityCard.hidden = !info.parentJid;
  if (info.parentJid) {
    ui.groupCommunityCopy.textContent = "Grup ini adalah bagian dari komunitas.";
    $("group-community-open").onclick = () => openGroupSettings(info.parentJid);
  }
  ui.groupLeave.disabled = false;
  loadGroupInvite(false);
}

function renderGroupParticipants(info, expanded = false) {
  ui.groupParticipants.replaceChildren();
  ui.groupParticipantCount.textContent = String(info.participants?.length || 0);
  if (!info.participants?.length) {
    ui.groupParticipants.append(createElement("p", "management-loading", "Belum ada data anggota."));
    return;
  }
  const sorted = [...info.participants].sort((a, b) => ({ owner: 0, admin: 1, member: 2 }[a.role] ?? 3) - ({ owner: 0, admin: 1, member: 2 }[b.role] ?? 3));
  const limit = expanded ? sorted.length : 150;
  for (const participant of sorted.slice(0, limit)) {
    const row = createElement("div", "participant-row");
    const name = participant.displayName || participant.username || participant.phoneNumber || participant.jid;
    const avatar = createElement("div", "avatar management-avatar");
    applyAvatar(avatar, name);
    avatar.dataset.avatarJid = participant.jid;
    avatar.dataset.avatarTitle = name;
    const copy = createElement("div", "participant-copy");
    copy.append(createElement("strong", "", name));
    const details = [];
    if (participant.phoneNumber) details.push(`+${participant.phoneNumber}`);
    if (participant.username) details.push(`@${participant.username}`);
    if (participant.role === "owner") details.push("Pemilik");
    else if (participant.role === "admin") details.push("Admin");
    copy.append(createElement("small", "", details.join(" · ") || participant.jid));
    row.append(avatar, copy);
    const self = isSelfParticipant(participant);
    if (info.isAdmin && !self && participant.role !== "owner") {
      const actions = createElement("div", "participant-actions");
      if (participant.role === "member") {
        const promote = createElement("button", "icon-button");
        promote.type = "button";
        promote.title = "Jadikan admin";
        promote.setAttribute("aria-label", `Jadikan ${name} admin`);
        promote.append(icon("arrow-up"));
        promote.addEventListener("click", () => changeParticipant(participant, "promote", name));
        actions.append(promote);
      }
      if (participant.role === "admin") {
        const demote = createElement("button", "icon-button");
        demote.type = "button";
        demote.title = "Cabut admin";
        demote.setAttribute("aria-label", `Cabut status admin ${name}`);
        demote.append(icon("arrow-down"));
        demote.addEventListener("click", () => changeParticipant(participant, "demote", name));
        actions.append(demote);
      }
      const remove = createElement("button", "icon-button");
      remove.type = "button";
      remove.title = "Keluarkan dari grup";
      remove.setAttribute("aria-label", `Keluarkan ${name} dari grup`);
      remove.append(icon("trash"));
      remove.addEventListener("click", () => changeParticipant(participant, "remove", name));
      actions.append(remove);
      row.append(actions);
    }
    ui.groupParticipants.append(row);
  }
  if (sorted.length > limit) {
    const more = createElement("button", "text-button participant-more", `Tampilkan ${sorted.length - limit} anggota lainnya`);
    more.type = "button";
    more.addEventListener("click", () => renderGroupParticipants(info, true));
    ui.groupParticipants.append(more);
  }
  observeManagementAvatars();
}

async function changeParticipant(participant, action, name) {
  if (!groupSettings) return;
  if (action === "remove" && !confirm(`Keluarkan ${name} dari grup?`)) return;
  try {
    await DesktopService.UpdateGroupParticipant(groupSettings.jid, participant.jid, action);
    showToast(action === "promote" ? `${name} kini admin` : action === "demote" ? `Status admin ${name} dicabut` : `${name} dikeluarkan`);
    await openGroupSettings(groupSettings.jid, true);
  } catch (error) {
    showToast(errorText(error), true);
  }
}

async function loadGroupInvite(reset = false) {
  if (!groupSettings) return;
  if (!groupSettings.isAdmin) {
    ui.groupInviteCode.textContent = "Hanya admin dapat melihat link";
    return;
  }
  if (reset && !confirm("Reset link undangan? Link lama tidak akan berlaku lagi.")) return;
  const cached = groupInviteCache.get(groupSettings.jid);
  if (!reset && cached && cached.expiresAt > Date.now()) {
    groupInviteLink = cached.link;
    ui.groupInviteCode.textContent = groupInviteLink;
    return;
  }
  try {
    groupInviteLink = await DesktopService.GroupInviteLink(groupSettings.jid, reset);
    groupInviteCache.set(groupSettings.jid, { link: groupInviteLink, expiresAt: Date.now() + GROUP_INVITE_TTL });
    ui.groupInviteCode.textContent = groupInviteLink || "Link tidak tersedia";
  } catch (error) {
    ui.groupInviteCode.textContent = "Link tidak tersedia";
    if (reset) showToast(errorText(error), true);
  }
}

async function loadGroupJoinRequests(jid) {
  const request = ++joinRequestsRequest;
  ui.groupJoinRequests.replaceChildren(createElement("p", "management-loading", "Memuat permintaan…"));
  try {
    const requests = await DesktopService.GroupJoinRequests(jid);
    if (request !== joinRequestsRequest || groupSettings?.jid !== jid) return;
    ui.groupRequestCount.textContent = String(requests.length);
    ui.groupJoinRequests.replaceChildren();
    if (!requests.length) {
      ui.groupJoinRequests.append(createElement("p", "management-loading", "Tidak ada permintaan baru."));
      return;
    }
    for (const entry of requests) {
      const row = createElement("div", "participant-row");
      const name = entry.jid.split("@")[0];
      const avatar = createElement("div", "avatar");
      applyAvatar(avatar, name);
      const copy = createElement("div", "participant-copy");
      copy.append(createElement("strong", "", `+${name}`));
      const requested = entry.requestedAt ? new Date(entry.requestedAt).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" }) : "Baru saja";
      copy.append(createElement("small", "", `Minta bergabung · ${requested}`));
      const actions = createElement("div", "participant-actions");
      const approve = createElement("button", "icon-button");
      approve.type = "button";
      approve.title = "Setujui";
      approve.setAttribute("aria-label", `Setujui ${name}`);
      approve.append(icon("check"));
      approve.addEventListener("click", () => resolveJoinRequest(entry.jid, "approve", name));
      const reject = createElement("button", "icon-button");
      reject.type = "button";
      reject.title = "Tolak";
      reject.setAttribute("aria-label", `Tolak ${name}`);
      reject.append(icon("close"));
      reject.addEventListener("click", () => resolveJoinRequest(entry.jid, "reject", name));
      actions.append(approve, reject);
      row.append(avatar, copy, actions);
      ui.groupJoinRequests.append(row);
    }
  } catch (error) {
    if (request === joinRequestsRequest) {
      ui.groupJoinRequests.replaceChildren(createElement("p", "management-loading", errorText(error)));
    }
  }
}

async function resolveJoinRequest(participant, action, name) {
  if (!groupSettings) return;
  try {
    await DesktopService.ResolveGroupJoinRequest(groupSettings.jid, participant, action);
    showToast(action === "approve" ? `${name} disetujui` : `Permintaan ${name} ditolak`);
    await openGroupSettings(groupSettings.jid, true);
  } catch (error) {
    showToast(errorText(error), true);
  }
}

async function changeGroupEphemeral() {
  if (!groupSettings) return;
  const select = ui.groupSettingEphemeral;
  const seconds = Number(select.value);
  select.disabled = true;
  try {
    await DesktopService.SetGroupDisappearing(groupSettings.jid, seconds);
    groupSettings.ephemeralSeconds = seconds;
    showToast(seconds ? "Pesan sementara diaktifkan" : "Pesan sementara dimatikan");
  } catch (error) {
    select.value = String(groupSettings.ephemeralSeconds || 0);
    showToast(errorText(error), true);
  } finally {
    select.disabled = !groupSettings?.isAdmin;
  }
}


async function saveGroupInfo(event) {
  event.preventDefault();
  if (!groupSettings) return;
  const name = ui.groupNameInput.value.trim();
  const topic = ui.groupTopicInput.value;
  const button = $("group-info-save");
  button.disabled = true;
  try {
    if (name !== groupSettings.name) await DesktopService.UpdateGroupName(groupSettings.jid, name);
    if (topic !== groupSettings.topic) await DesktopService.UpdateGroupDescription(groupSettings.jid, topic);
    showToast("Info grup disimpan");
    ui.groupName.textContent = name;
    ui.groupTopic.textContent = topic || "Belum ada deskripsi";
    await openGroupSettings(groupSettings.jid, true);
    scheduleSettingsReload();
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    button.disabled = !groupSettings?.isAdmin;
  }
}

async function changeGroupPhoto() {
  if (!groupSettings) return;
  const button = ui.groupPhotoChange;
  button.disabled = true;
  try {
    const path = await DesktopService.ChooseGroupPhoto();
    if (!path) return;
    await DesktopService.SetGroupPhoto(groupSettings.jid, path);
    avatarCache.delete(groupSettings.jid);
    emitAvatarInvalidation(groupSettings.jid);
    showToast("Foto grup diperbarui");
    await openGroupSettings(groupSettings.jid, true);
    scheduleSettingsReload();
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    button.disabled = !groupSettings?.isAdmin;
  }
}

async function changeGroupSetting(input, key) {
  if (!groupSettings) return;
  input.disabled = true;
  const enabled = input.checked;
  try {
    await DesktopService.UpdateGroupSetting(groupSettings.jid, key, enabled);
    if (key === "locked") groupSettings.isLocked = enabled;
    if (key === "announce") groupSettings.isAnnounce = enabled;
    if (key === "join_approval") groupSettings.joinApproval = enabled;
    if (key === "member_add") groupSettings.memberAddMode = enabled ? "all_member_add" : "admin_add";
    if (key === "join_approval") {
      ui.groupRequestsCard.hidden = !enabled;
      if (enabled) loadGroupJoinRequests(groupSettings.jid);
    }
    showToast("Pengaturan grup diperbarui");
  } catch (error) {
    input.checked = !enabled;
    showToast(errorText(error), true);
  } finally {
    input.disabled = !groupSettings?.isAdmin;
  }
}

async function addGroupParticipant(event) {
  event.preventDefault();
  if (!groupSettings) return;
  const input = $("group-participant-input");
  const value = input.value.trim();
  if (!value) return;
  const submit = event.submitter;
  if (submit) submit.disabled = true;
  try {
    await DesktopService.UpdateGroupParticipant(groupSettings.jid, value, "add");
    input.value = "";
    showToast("Anggota ditambahkan");
    await openGroupSettings(groupSettings.jid, true);
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    if (submit) submit.disabled = false;
  }
}

async function leaveCurrentGroup() {
  if (!groupSettings) return;
  if (!confirm(`Keluar dari ${groupSettings.name || "grup ini"}?`)) return;
  ui.groupLeave.disabled = true;
  try {
    await DesktopService.LeaveGroup(groupSettings.jid);
    ui.groupDialog.close();
    groupSettings = null;
    selectedJID = "";
    document.body.classList.remove("chat-open");
    ui.header.hidden = true;
    ui.messages.hidden = true;
    ui.composer.hidden = true;
    ui.empty.hidden = false;
    await refreshChats();
    settingsLoaded.groups = false;
    settingsLoaded.communities = false;
    await refreshSettingsTab(activeSettingsTab, true);
    showToast("Kamu keluar dari grup");
  } catch (error) {
    ui.groupLeave.disabled = false;
    showToast(errorText(error), true);
  }
}

function emitAvatarInvalidation(jid) {
  avatarCache.delete(jid);
  avatarPending.delete(jid);
}

function scheduleSettingsReload() {
  clearTimeout(settingsRefreshTimer);
  settingsRefreshTimer = setTimeout(() => {
    settingsLoaded.groups = false;
    settingsLoaded.communities = false;
    if (document.body.classList.contains("settings-view")) refreshSettingsTab(activeSettingsTab, true);
  }, 250);
}

function copyText(value, message = "Disalin") {
  const text = String(value || "").trim();
  if (!text) return;
  if (navigator.clipboard?.writeText) {
    navigator.clipboard.writeText(text).then(() => showToast(message)).catch(() => fallbackCopy(text, message));
  } else {
    fallbackCopy(text, message);
  }
}

function fallbackCopy(text, message) {
  const textarea = createElement("textarea");
  textarea.value = text;
  textarea.style.position = "fixed";
  textarea.style.opacity = "0";
  document.body.append(textarea);
  textarea.select();
  try { document.execCommand("copy"); showToast(message); } catch { showToast("Gagal menyalin", true); }
  textarea.remove();
}

function createElement(tag, className, text) {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (text !== undefined) element.textContent = text;
  return element;
}

function renderChatList() {
  const query = ui.search.value.trim().toLocaleLowerCase("id");
  const visible = chats.filter((chat) => `${chat.title} ${chat.jid} ${chat.preview}`.toLocaleLowerCase("id").includes(query));
  ui.chatList.replaceChildren();
  ui.chatCount.textContent = String(visible.length);
  ui.chatListEmpty.hidden = visible.length > 0;
  ui.chatListEmpty.textContent = chats.length ? "Tidak ada chat yang cocok." : "Belum ada chat. Pairing atau mulai chat baru dengan tombol Baru.";
  for (const chat of visible) {
    const button = createElement("button", `chat-item${chat.jid === selectedJID ? " active" : ""}`);
    button.type = "button";
    button.setAttribute("role", "listitem");
    button.setAttribute("aria-label", `${chat.title}, ${chat.unread} pesan belum dibaca`);
    const avatar = createElement("div", "avatar");
    applyAvatar(avatar, chat.title);
    avatar.dataset.avatarJid = chat.jid;
    avatar.dataset.avatarTitle = chat.title;
    button.append(avatar);
    const copy = createElement("div", "chat-copy");
    const titleRow = createElement("div", "chat-title-row");
    titleRow.append(createElement("span", "chat-title", chat.title));
    copy.append(titleRow, createElement("span", "chat-preview", chat.preview || "Belum ada pesan"));
    const meta = createElement("div", "chat-meta");
    meta.append(createElement("span", "", formatTime(chat.timestamp)));
    if (chat.unread > 0) meta.append(createElement("span", "unread-badge", String(chat.unread)));
    button.append(copy, meta);
    button.addEventListener("click", () => selectChat(chat.jid));
    ui.chatList.append(button);
  }
  observeChatAvatars();
}

async function refreshChats() {
  try {
    chats = await DesktopService.Chats();
    renderChatList();
    const selected = chats.find((chat) => chat.jid === selectedJID);
    if (selected) {
      ui.title.textContent = selected.title;
      applyAvatar(ui.avatar, selected.title);
      loadAvatar(ui.avatar, selected.jid, selected.title);
    }
  } catch (error) {
    showToast(errorText(error), true);
  }
}

function scheduleRefresh() {
  clearTimeout(refreshTimer);
  refreshTimer = setTimeout(async () => {
    await refreshChats();
    if (selectedJID) await loadMessages(false);
  }, 160);
}

async function selectChat(jid) {
  closeStatusView();
  closeSettingsView();
  selectedJID = jid;
  replyTarget = null;
  updateReplyBar();
  const chat = chats.find((item) => item.jid === jid);
  ui.header.hidden = false;
  ui.empty.hidden = true;
  ui.messages.hidden = false;
  ui.composer.hidden = false;
  ui.groupInfoButton.hidden = !(isGroupJID(jid) || isUserJID(jid));
  ui.groupInfoButton.title = isGroupJID(jid) ? "Info dan pengaturan grup" : "Info kontak";
  ui.groupInfoButton.setAttribute("aria-label", ui.groupInfoButton.title);
  ui.title.textContent = chat?.title || jid;
  applyAvatar(ui.avatar, chat?.title || jid);
  loadAvatar(ui.avatar, jid, chat?.title || jid);
  ui.subtitle.textContent = currentStatus.detail || jid;
  document.body.classList.add("chat-open");
  renderChatList();
  await loadMessages(true);
  if (currentStatus.state === "online") {
    DesktopService.MarkRead(jid).then(() => refreshChats()).catch((error) => showToast(errorText(error), true));
  }
  ui.input.focus();
}

function deliveryLabel(delivery) {
  return { sent: "✓", delivered: "✓✓", read: "✓✓", played: "▶", queued: "↻" }[delivery] || "";
}

function mediaLabel(type) {
  return { image: "Gambar", sticker: "Stiker", video: "Video", audio: "Audio", document: "Dokumen" }[type] || "Media";
}

function inlineMediaKey(jid, messageID) {
  return `${jid}:${messageID}`;
}

function createInlineMediaButton(message, jid) {
  const isSticker = message.mediaType === "sticker";
  const button = createElement("button", `media-inline${isSticker ? " sticker" : ""}`);
  button.type = "button";
  button.dataset.jid = jid;
  button.dataset.messageId = message.id;
  button.setAttribute("aria-label", `${mediaLabel(message.mediaType)} dari ${message.fromMe ? "kamu" : message.sender || "kontak"}`);
  const image = createElement("img");
  image.alt = isSticker ? "Stiker WhatsApp" : "Foto WhatsApp";
  image.loading = "lazy";
  const loading = createElement("span", "media-loading");
  loading.append(icon(isSticker ? "sticker" : "image"), createElement("span", "", "Memuat…"));
  button.append(image, loading);
  button.addEventListener("click", () => {
    const cached = inlineMediaCache.get(inlineMediaKey(jid, message.id));
    if (cached) showMediaDialog(cached, message);
    else previewMedia(message);
  });
  const cached = inlineMediaCache.get(inlineMediaKey(jid, message.id));
  if (cached) {
    image.src = cached.dataUrl;
    button.classList.add("loaded");
  }
  return button;
}

function observeInlineImages() {
  if (inlineObserver) inlineObserver.disconnect();
  inlineObserver = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue;
      inlineObserver.unobserve(entry.target);
      loadInlineMedia(entry.target);
    }
  }, { root: ui.messages, rootMargin: "180px 0px" });
  for (const button of ui.messages.querySelectorAll(".media-inline:not(.loaded):not(.failed)")) inlineObserver.observe(button);
}

async function loadInlineMedia(button) {
  if (button.dataset.started) return;
  button.dataset.started = "true";
  const jid = button.dataset.jid;
  const messageID = button.dataset.messageId;
  try {
    const preview = await DesktopService.PreviewMedia(jid, messageID);
    inlineMediaCache.set(inlineMediaKey(jid, messageID), preview);
    const image = button.querySelector("img");
    if (image) image.src = preview.dataUrl;
    button.classList.add("loaded");
  } catch (error) {
    button.classList.add("failed");
    const label = button.querySelector(".media-loading span");
    if (label) label.textContent = "Klik untuk memuat ulang";
    showToast(errorText(error), true);
  }
}

function messageBodyText(message) {
  if (message.deleted) return "Pesan ini telah dihapus";
  if (!message.mediaType) return message.text;
  const bareLabels = new Set(["📷 Foto", "🎬 Video", "🎵 Audio", "📄 Dokumen", "Stiker", "Gambar", "Video", "Audio", "Dokumen"]);
  return bareLabels.has(message.text) ? "" : message.text;
}

function renderMessage(message) {
  const row = createElement("article", `message-row${message.fromMe ? " mine" : ""}`);
  const bubble = createElement("div", "message-bubble");
  if (message.sender && !message.fromMe) bubble.append(createElement("span", "message-sender", message.sender));
  if (message.replyPreview) bubble.append(createElement("div", "reply-preview", message.replyPreview));

  if (message.mediaType) {
    const isImage = message.mediaType === "image" || message.mediaType === "sticker";
    if (isImage) {
      bubble.append(createInlineMediaButton(message, selectedJID));
    } else {
      const media = createElement("button", `media-button${message.mediaType === "video" ? " media-video-button" : ""}`);
      media.type = "button";
      if (message.mediaType === "video") {
        const play = createElement("span", "media-play");
        play.append(icon("play"));
        media.append(play, createElement("span", "", "Video · Putar langsung"));
        media.addEventListener("click", () => previewMedia(message));
      } else {
        const mediaIcon = createElement("span", "media-icon");
        mediaIcon.append(icon("file"));
        media.append(mediaIcon, createElement("span", "", `${mediaLabel(message.mediaType)} · Buka file`));
        media.addEventListener("click", () => openMedia(message));
      }
      bubble.append(media);
    }
  }

  const text = createElement("p", `message-text${message.deleted ? " deleted" : ""}`, messageBodyText(message));
  bubble.append(text);
  if (Object.keys(message.reactions || {}).length) {
    const reactions = createElement("div", "reaction-list");
    for (const reaction of new Set(Object.values(message.reactions))) reactions.append(createElement("span", "reaction-chip", reaction));
    bubble.append(reactions);
  }
  const footer = createElement("div", "message-footer");
  if (message.edited) footer.append(createElement("span", "", "diedit"));
  footer.append(createElement("time", "", formatTime(message.timestamp)));
  if (message.fromMe && message.delivery) footer.append(createElement("span", `delivery ${message.delivery}`, deliveryLabel(message.delivery)));
  bubble.append(footer);

  const actions = createElement("div", "message-actions");
  if (!message.deleted) {
    const reply = createElement("button", "icon-button");
    reply.append(icon("reply"));
    reply.type = "button";
    reply.title = "Balas";
    reply.setAttribute("aria-label", "Balas pesan");
    reply.addEventListener("click", () => {
      replyTarget = message;
      updateReplyBar();
      ui.input.focus();
    });
    actions.append(reply);
  }
  if (message.text) {
    const copy = createElement("button", "icon-button");
    copy.append(icon("copy"));
    copy.type = "button";
    copy.title = "Salin teks";
    copy.setAttribute("aria-label", "Salin teks pesan");
    copy.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(message.text);
        showToast("Teks disalin");
      } catch (error) {
        showToast(errorText(error), true);
      }
    });
    actions.append(copy);
  }
  bubble.append(actions);
  row.append(bubble);
  return row;
}

async function loadMessages(forceScroll) {
  if (!selectedJID) return;
  const request = ++messageRequest;
  const jid = selectedJID;
  const distanceFromBottom = ui.messages.scrollHeight - ui.messages.scrollTop - ui.messages.clientHeight;
  try {
    const messages = await DesktopService.Messages(jid);
    if (request !== messageRequest || jid !== selectedJID) return;
    ui.messages.replaceChildren();
    let previousDay = "";
    for (const message of messages) {
      const day = message.timestamp ? new Date(message.timestamp * 1000).toDateString() : "unknown";
      if (day !== previousDay && message.timestamp) {
        ui.messages.append(createElement("div", "date-separator", formatDay(message.timestamp)));
        previousDay = day;
      }
      ui.messages.append(renderMessage(message));
    }
    observeInlineImages();
    if (forceScroll || distanceFromBottom < 140) ui.messages.scrollTop = ui.messages.scrollHeight;
  } catch (error) {
    showToast(errorText(error), true);
  }
}

function updateReplyBar() {
  ui.replyBar.hidden = !replyTarget;
  if (!replyTarget) return;
  ui.replySender.textContent = `Membalas ${replyTarget.fromMe ? "diri sendiri" : replyTarget.sender || "pesan"}`;
  ui.replyPreview.textContent = replyTarget.text || mediaLabel(replyTarget.mediaType);
}

async function sendCurrentMessage() {
  const text = ui.input.value.trim();
  if (!text || !selectedJID || sending) return;
  sending = true;
  ui.send.disabled = true;
  try {
    const result = replyTarget
      ? await DesktopService.Reply(selectedJID, replyTarget.id, text)
      : await DesktopService.SendText(selectedJID, text);
    ui.input.value = "";
    ui.input.style.height = "auto";
    replyTarget = null;
    updateReplyBar();
    if (result.warning) {
      showToast(`Pesan diterima server, tetapi cache perlu diperiksa: ${result.warning}`, true);
    } else {
      showToast(result.queued ? "Offline: pesan disimpan di outbox" : "Pesan dikirim");
    }
    await refreshChats();
    await loadMessages(true);
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    sending = false;
    ui.send.disabled = false;
    ui.input.focus();
  }
}

function showMediaDialog(preview, message) {
  activeMedia = message;
  ui.mediaVideo.pause();
  ui.mediaVideo.removeAttribute("src");
  ui.mediaPreview.removeAttribute("src");
  ui.mediaPreview.hidden = preview.mediaType === "video";
  ui.mediaVideo.hidden = preview.mediaType !== "video";
  ui.mediaTitle.textContent = preview.mediaType === "video" ? "Putar video" : preview.mediaType === "sticker" ? "Stiker" : "Foto";
  if (preview.mediaType === "video") {
    ui.mediaVideo.src = preview.dataUrl;
    ui.mediaVideo.play().catch(() => {});
  } else {
    ui.mediaPreview.src = preview.dataUrl;
  }
  ui.mediaPath.textContent = preview.path;
  if (!ui.mediaDialog.open) ui.mediaDialog.showModal();
}

async function previewMedia(message) {
  try {
    showToast("Memuat media langsung…");
    const preview = await DesktopService.PreviewMedia(selectedJID, message.id);
    if (message.mediaType === "image" || message.mediaType === "sticker") inlineMediaCache.set(inlineMediaKey(selectedJID, message.id), preview);
    showMediaDialog(preview, message);
  } catch (error) {
    showToast(errorText(error), true);
  }
}

function clearStatusViewerMedia() {
  statusViewerRequest += 1;
  ui.statusViewerVideo.pause();
  ui.statusViewerVideo.removeAttribute("src");
  ui.statusViewerVideo.load();
  ui.statusViewerAudio.pause();
  ui.statusViewerAudio.removeAttribute("src");
  ui.statusViewerAudio.load();
  ui.statusViewerImage.removeAttribute("src");
  ui.statusViewerImage.hidden = true;
  ui.statusViewerVideo.hidden = true;
  ui.statusViewerAudio.hidden = true;
  ui.statusViewerMedia.hidden = true;
  ui.statusLoading.hidden = true;
}

function applyStatusMedia(preview) {
  ui.statusLoading.hidden = true;
  if (preview.mediaType === "video") {
    ui.statusViewerImage.hidden = true;
    ui.statusViewerAudio.hidden = true;
    ui.statusViewerVideo.src = preview.dataUrl;
    ui.statusViewerVideo.hidden = false;
  } else if (preview.mediaType === "audio") {
    ui.statusViewerImage.hidden = true;
    ui.statusViewerVideo.hidden = true;
    ui.statusViewerAudio.src = preview.dataUrl;
    ui.statusViewerAudio.hidden = false;
  } else {
    ui.statusViewerVideo.hidden = true;
    ui.statusViewerAudio.hidden = true;
    ui.statusViewerImage.src = preview.dataUrl;
    ui.statusViewerImage.hidden = false;
  }
}

function statusDisplayText(status) {
  const bareLabels = new Set(["📷 Foto", "🎬 Video", "Stiker"]);
  return bareLabels.has(status.text) ? "" : status.text;
}

async function renderStatusViewer() {
  const group = activeStatusGroup;
  const status = group?.statuses?.[activeStatusIndex];
  if (!status) return;
  clearStatusViewerMedia();
  applyAvatar(ui.statusViewerAvatar, group.name);
  loadAvatar(ui.statusViewerAvatar, group.sender, group.name);
  ui.statusViewerName.textContent = group.name;
  ui.statusViewerTime.textContent = `${formatStatusAge(status.timestamp)} · ${formatTime(status.timestamp)}`;
  ui.statusViewerText.textContent = statusDisplayText(status);
  ui.statusProgress.replaceChildren();
  group.statuses.forEach((item, index) => {
    const segment = createElement("span", index < activeStatusIndex ? "seen" : index === activeStatusIndex ? "active" : "");
    ui.statusProgress.append(segment);
  });
  ui.statusPosition.textContent = `${activeStatusIndex + 1} / ${group.statuses.length}`;
  ui.statusPrev.disabled = activeStatusIndex === 0;
  ui.statusNext.disabled = false;
  if (!status.viewed) {
    status.viewed = true;
    renderStatusList();
    DesktopService.MarkStatusViewed(status.id).catch((error) => showToast(errorText(error), true));
  }
  if (!status.mediaType) return;

  ui.statusViewerMedia.hidden = false;
  ui.statusLoading.hidden = false;
  ui.statusLoading.textContent = "Memuat media…";
  const key = inlineMediaKey(status.sender, status.id);
  const cached = statusMediaCache.get(key);
  if (cached) {
    applyStatusMedia(cached);
    return;
  }
  const request = ++statusViewerRequest;
  try {
    const preview = await DesktopService.PreviewStatusMedia(status.sender, status.id);
    if (request !== statusViewerRequest) return;
    statusMediaCache.set(key, preview);
    applyStatusMedia(preview);
  } catch (error) {
    if (request !== statusViewerRequest) return;
    ui.statusLoading.hidden = false;
    ui.statusLoading.textContent = "Media gagal dimuat";
    showToast(errorText(error), true);
  }
}

function openStatusGroup(group) {
  activeStatusGroup = group;
  activeStatusIndex = Math.max(0, group.statuses.findIndex((status) => !status.viewed));
  if (!ui.statusViewer.open) ui.statusViewer.showModal();
  renderStatusViewer();
}

function moveStatus(delta) {
  if (!activeStatusGroup) return;
  const next = activeStatusIndex + delta;
  if (next < 0) return;
  if (next >= activeStatusGroup.statuses.length) {
    ui.statusViewer.close();
    return;
  }
  activeStatusIndex = next;
  renderStatusViewer();
}

function closeStatusViewer() {
  clearStatusViewerMedia();
  if (ui.statusViewer.open) ui.statusViewer.close();
}

async function setStatusComposerBusy(busy) {
  ui.statusSendText.disabled = busy;
  ui.statusSendMedia.disabled = busy || !ui.statusMediaPath.value;
  const choose = $("choose-status-media");
  choose.disabled = busy;
}

async function sendStatusText() {
  const text = ui.statusCaption.value.trim();
  if (!text) {
    showToast("Tulis teks status terlebih dahulu", true);
    ui.statusCaption.focus();
    return;
  }
  await setStatusComposerBusy(true);
  try {
    await DesktopService.SendStatusText(text);
    ui.statusComposer.close();
    showToast("Status dibagikan");
    await loadStatuses();
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    await setStatusComposerBusy(false);
  }
}

async function sendStatusMedia() {
  const path = ui.statusMediaPath.value;
  if (!path) {
    showToast("Pilih foto atau video terlebih dahulu", true);
    return;
  }
  await setStatusComposerBusy(true);
  try {
    await DesktopService.SendStatusMedia(path, ui.statusCaption.value);
    ui.statusComposer.close();
    showToast("Status media dibagikan");
    await loadStatuses();
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    await setStatusComposerBusy(false);
  }
}

async function sendSticker() {
  if (!selectedJID) return;
  const button = $("sticker-button");
  button.disabled = true;
  try {
    const path = await DesktopService.ChooseSticker();
    if (!path) return;
    showToast("Mengirim stiker…");
    const result = await DesktopService.SendSticker(selectedJID, path);
    showToast(result.warning || "Stiker dikirim", Boolean(result.warning));
    await refreshChats();
    await loadMessages(true);
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    button.disabled = false;
  }
}

async function openMedia(message) {
  try {
    showToast("Mengunduh dan membuka media…");
    await DesktopService.OpenMedia(selectedJID, message.id);
  } catch (error) {
    showToast(errorText(error), true);
  }
}

async function loadOutbox() {
  try {
    const items = await DesktopService.Outbox();
    ui.outboxList.replaceChildren();
    ui.retryOutbox.disabled = items.length === 0;
    if (!items.length) {
      ui.outboxList.append(createElement("p", "list-empty", "Outbox kosong. Semua pesan sudah dikirim."));
      return;
    }
    for (const item of items) {
      const card = createElement("article", "outbox-item");
      const header = createElement("header");
      header.append(createElement("span", "", item.jid), createElement("time", "", `${formatDay(item.timestamp)} · ${formatTime(item.timestamp)}`));
      card.append(header, createElement("p", "", item.text));
      if (item.attempts) card.append(createElement("p", "outbox-error", `${item.attempts} percobaan · ${item.lastError || "belum terkirim"}`));
      ui.outboxList.append(card);
    }
  } catch (error) {
    showToast(errorText(error), true);
  }
}

function openNewChat() {
  ui.newChatForm.reset();
  ui.newChatDialog.showModal();
  ui.newChatPhone.focus();
}

function focusSearch() {
  document.body.classList.remove("chat-open");
  closeStatusView();
  ui.search.focus();
  ui.search.select();
}

ui.search.addEventListener("input", renderChatList);
$("chats-destination").addEventListener("click", () => {
  closeStatusView();
  closeSettingsView();
  setActiveDestination("chats");
  focusSearch();
});
$("status-destination").addEventListener("click", openStatusView);
$("settings-destination").addEventListener("click", () => openSettingsView(activeSettingsTab));
$("settings-refresh").addEventListener("click", () => refreshSettingsTab(activeSettingsTab, true));
$("privacy-refresh").addEventListener("click", () => loadPrivacy(true));
$("settings-outbox").addEventListener("click", () => $("outbox-button").click());
$("profile-qr-load").addEventListener("click", () => loadContactQRCode(false));
$("profile-qr-reset").addEventListener("click", () => {
  if (confirm("Reset kode kontak? Kode lama tidak akan berlaku lagi.")) loadContactQRCode(true);
});
$("profile-qr-copy").addEventListener("click", () => copyText(ui.profileQRCode.dataset.code || ui.profileQRCode.textContent, "Kode kontak disalin"));
$("profile-about-edit").addEventListener("click", openProfileAboutEditor);
$("profile-about-cancel").addEventListener("click", closeProfileAboutEditor);
$("profile-about-form").addEventListener("submit", saveProfileAbout);
$("create-group-open").addEventListener("click", () => openCreateGroup("group"));
$("create-community-open").addEventListener("click", () => openCreateGroup("community"));
$("join-group-open").addEventListener("click", () => { ui.joinGroupForm.reset(); ui.joinGroupDialog.showModal(); ui.joinGroupLink.focus(); });
ui.createGroupForm.addEventListener("submit", submitCreateGroup);
ui.joinGroupForm.addEventListener("submit", submitJoinGroup);
$("group-info-form").addEventListener("submit", saveGroupInfo);
$("group-photo-change").addEventListener("click", changeGroupPhoto);
$("group-invite-copy").addEventListener("click", () => copyText(groupInviteLink || ui.groupInviteCode.textContent, "Link undangan disalin"));
$("group-invite-reset").addEventListener("click", () => loadGroupInvite(true));
$("group-participant-add").addEventListener("submit", addGroupParticipant);
ui.groupLeave.addEventListener("click", leaveCurrentGroup);
ui.groupInfoButton.addEventListener("click", () => {
  if (isGroupJID(selectedJID)) openGroupSettings(selectedJID);
  else if (isUserJID(selectedJID)) openContactProfile(selectedJID);
});
$("contact-phone-copy").addEventListener("click", () => copyText(contactProfile?.phone ? `+${contactProfile.phone}` : "", "Nomor disalin"));
for (const button of ui.settingsTabs.querySelectorAll("[data-settings-tab]")) {
  button.addEventListener("click", () => switchSettingsTab(button.dataset.settingsTab));
}
const groupSettingInputs = {
  "group-setting-locked": "locked",
  "group-setting-announce": "announce",
  "group-setting-approval": "join_approval",
  "group-setting-member-add": "member_add",
};
for (const [id, key] of Object.entries(groupSettingInputs)) $(id).addEventListener("change", (event) => changeGroupSetting(event.currentTarget, key));
ui.groupSettingEphemeral.addEventListener("change", changeGroupEphemeral);
$("status-refresh").addEventListener("click", () => loadStatuses());
$("status-create").addEventListener("click", openStatusComposer);
$("status-hero-create").addEventListener("click", openStatusComposer);
$("choose-status-media").addEventListener("click", async () => {
  try {
    const path = await DesktopService.ChooseStatusMedia();
    if (!path) return;
    ui.statusMediaPath.value = path;
    ui.statusSendMedia.disabled = false;
  } catch (error) {
    showToast(errorText(error), true);
  }
});
ui.statusSendText.addEventListener("click", sendStatusText);
ui.statusSendMedia.addEventListener("click", sendStatusMedia);
$("status-viewer-close").addEventListener("click", closeStatusViewer);
ui.statusPrev.addEventListener("click", () => moveStatus(-1));
ui.statusNext.addEventListener("click", () => moveStatus(1));
ui.statusViewer.addEventListener("close", () => {
  clearStatusViewerMedia();
  activeStatusGroup = null;
});
$("back-button").addEventListener("click", () => document.body.classList.remove("chat-open"));
$("sticker-button").addEventListener("click", sendSticker);
$("cancel-reply").addEventListener("click", () => { replyTarget = null; updateReplyBar(); });
ui.composer.addEventListener("submit", (event) => { event.preventDefault(); sendCurrentMessage(); });
document.addEventListener("keydown", (event) => {
  if ((event.ctrlKey || event.metaKey) && event.key.toLocaleLowerCase("id") === "k") {
    event.preventDefault();
    focusSearch();
    return;
  }
  if (ui.statusViewer.open && event.key === "ArrowLeft") {
    event.preventDefault();
    moveStatus(-1);
  } else if (ui.statusViewer.open && event.key === "ArrowRight") {
    event.preventDefault();
    moveStatus(1);
  }
});
ui.input.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
    event.preventDefault();
    sendCurrentMessage();
  }
});
ui.input.addEventListener("input", () => {
  ui.input.style.height = "auto";
  ui.input.style.height = `${Math.min(ui.input.scrollHeight, 120)}px`;
});

$("new-chat-button").addEventListener("click", openNewChat);
$("empty-new-chat").addEventListener("click", openNewChat);
ui.newChatForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  try {
    const jid = await DesktopService.NewChat(ui.newChatPhone.value, ui.newChatTitle.value);
    ui.newChatDialog.close();
    await refreshChats();
    await selectChat(jid);
  } catch (error) {
    showToast(errorText(error), true);
  }
});

$("attachment-button").addEventListener("click", () => {
  ui.attachmentForm.reset();
  ui.attachmentPath.value = "";
  ui.attachmentDialog.showModal();
});
$("choose-attachment").addEventListener("click", async () => {
  try {
    const path = await DesktopService.ChooseAttachment();
    if (path) ui.attachmentPath.value = path;
  } catch (error) {
    showToast(errorText(error), true);
  }
});
ui.attachmentForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!selectedJID || !ui.attachmentPath.value) return;
  ui.sendAttachment.disabled = true;
  try {
    const result = await DesktopService.SendAttachment(selectedJID, ui.attachmentPath.value, ui.attachmentCaption.value);
    ui.attachmentDialog.close();
    showToast(result.warning ? `Lampiran diterima server, tetapi: ${result.warning}` : "Lampiran dikirim", Boolean(result.warning));
    await refreshChats();
    await loadMessages(true);
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    ui.sendAttachment.disabled = false;
  }
});

$("history-button").addEventListener("click", async () => {
  if (!selectedJID) return;
  const button = $("history-button");
  button.disabled = true;
  try {
    await DesktopService.RequestHistory(selectedJID);
    showToast("Riwayat diminta; pesan akan muncul setelah diterima");
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    button.disabled = false;
  }
});

$("outbox-button").addEventListener("click", async () => {
  ui.outboxDialog.showModal();
  await loadOutbox();
});
ui.retryOutbox.addEventListener("click", async () => {
  ui.retryOutbox.disabled = true;
  try {
    const result = await DesktopService.RetryOutbox();
    if (result.error) {
      showToast(`${result.sent} terkirim · ${result.left} tersisa · ${result.error}`, true);
    } else {
      showToast(`${result.sent} pesan terkirim · ${result.left} tersisa`);
    }
    await refreshChats();
    if (selectedJID) await loadMessages(true);
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    await loadOutbox();
  }
});

ui.openMedia.addEventListener("click", () => { if (activeMedia) openMedia(activeMedia); });
ui.mediaDialog.addEventListener("close", () => {
  ui.mediaVideo.pause();
  ui.mediaVideo.removeAttribute("src");
  ui.mediaVideo.load();
  ui.mediaPreview.removeAttribute("src");
});
for (const button of document.querySelectorAll("[data-close]")) {
  button.addEventListener("click", () => $(button.dataset.close).close());
}
for (const dialog of document.querySelectorAll("dialog")) {
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) {
      const bounds = dialog.getBoundingClientRect();
      if (event.clientX < bounds.left || event.clientX > bounds.right || event.clientY < bounds.top || event.clientY > bounds.bottom) dialog.close();
    }
  });
}

Events.On("desktop:status", (event) => updateStatus(event.data));
Events.On("chats:changed", scheduleRefresh);
Events.On("statuses:changed", scheduleStatusRefresh);
Events.On("groups:changed", () => {
  settingsLoaded.groups = false;
  settingsLoaded.communities = false;
  if (document.body.classList.contains("settings-view")) scheduleSettingsReload();
});
Events.On("avatars:changed", (event) => {
  const jid = typeof event.data === "string" ? event.data : "";
  if (jid) {
    avatarCache.delete(jid);
    avatarPending.delete(jid);
  } else {
    avatarCache.clear();
    avatarPending.clear();
  }
  scheduleRefresh();
  if (!ui.statusPage.hidden) loadStatuses(false);
  if (profileState?.jid && (!jid || jid === profileState.jid)) loadAvatar(ui.profileAvatar, profileState.jid, ui.profileName.textContent);
  if (groupSettings?.jid && (!jid || jid === groupSettings.jid)) loadAvatar(ui.groupAvatar, groupSettings.jid, groupSettings.name);
  if (document.body.classList.contains("settings-view")) scheduleSettingsReload();
});
ui.pairAgain.addEventListener("click", async () => {
  ui.pairAgain.disabled = true;
  showToast("Menghapus sesi lama dan menyiapkan QR baru…");
  try {
    await DesktopService.PairAgain();
  } catch (error) {
    showToast(errorText(error), true);
  } finally {
    ui.pairAgain.disabled = false;
  }
});

Promise.all([DesktopService.GetStatus(), DesktopService.Chats()]).then(([status, initialChats]) => {
  updateStatus(status);
  chats = initialChats;
  renderChatList();
}).catch((error) => showToast(errorText(error), true));
DesktopService.Statuses().then((initialStatuses) => {
  statuses = initialStatuses;
  renderStatusList();
}).catch((error) => showToast(errorText(error), true));
