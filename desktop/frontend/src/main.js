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
const AVATAR_MISSING_TTL = 10 * 60 * 1000;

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
  document.body.classList.remove("chat-open");
  document.body.classList.add("status-view");
  ui.statusPage.hidden = false;
  $("status-destination").classList.add("active");
  $("chats-destination").classList.remove("active");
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
  selectedJID = jid;
  replyTarget = null;
  updateReplyBar();
  const chat = chats.find((item) => item.jid === jid);
  ui.header.hidden = false;
  ui.empty.hidden = true;
  ui.messages.hidden = false;
  ui.composer.hidden = false;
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
  focusSearch();
});
$("status-destination").addEventListener("click", openStatusView);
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
