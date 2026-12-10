<script lang="ts">
  import { getLocalTimeZone, today } from "@internationalized/date";
  import { onMount, tick, untrack } from "svelte";
  import { ApiError } from "#lib/api.js";
  import {
    createBookingSchemas,
    normalizeBookingApiFieldErrors,
    zodFieldErrors,
  } from "#lib/schema/index.js";
  import { clearApiErrors, setFieldError } from "#lib/form-errors.js";
  import {
    bookingDraftStorageKey,
    clearBookingDraft,
    clearDraftImages,
    readBookingDraft,
    readDraftImages,
    writeBookingDraft,
    writeDraftImages,
    type DraftImage,
  } from "#lib/booking-draft.js";
  import {
    bookingTypeLabels,
    genderLabels,
    idTypeLabels,
    paxCategoryLabels,
    paymentTypeLabels,
    requiredRoomCount,
    touristTypeLabels,
  } from "#lib/booking.js";
  import { TRIGGER_WINDOW_MINUTES } from "#lib/constants/booking.js";
  import { OTP_PATHS, OTP_PATH_LABELS } from "#lib/constants/settings.js";
  import { FIELD_ORDER, ROSTER_FIELDS } from "#lib/constants/booking-form.js";
  import { PAX_CATEGORIES } from "#lib/constants/passenger.js";
  import {
    formatIndiaDayTime,
    indiaDateTimeInput,
    toIndiaTimestamp,
  } from "#lib/format.js";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import ArrowRightIcon from "@lucide/svelte/icons/arrow-right";
  import BedDoubleIcon from "@lucide/svelte/icons/bed-double";
  import CalendarDaysIcon from "@lucide/svelte/icons/calendar-days";
  import EyeIcon from "@lucide/svelte/icons/eye";
  import CheckIcon from "@lucide/svelte/icons/check";
  import InfoIcon from "@lucide/svelte/icons/info";
  import LoaderCircleIcon from "@lucide/svelte/icons/loader-circle";
  import PencilIcon from "@lucide/svelte/icons/pencil";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import RotateCcwIcon from "@lucide/svelte/icons/rotate-ccw";
  import SaveIcon from "@lucide/svelte/icons/save";
  import SlidersHorizontalIcon from "@lucide/svelte/icons/sliders-horizontal";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";
  import UsersIcon from "@lucide/svelte/icons/users";
  import * as Alert from "#lib/components/ui/alert/index.js";
  import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
  import * as Dialog from "#lib/components/ui/dialog/index.js";
  import { Badge } from "#lib/components/ui/badge/index.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { ButtonGroup } from "#lib/components/ui/button-group/index.js";
  import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
  import * as Field from "#lib/components/ui/field/index.js";
  import {
    createAppForm,
    FormCombobox,
    FormDateRangePicker,
    FormDateTimePicker,
    FormTimePicker,
  } from "#lib/components/ui/form/index.js";
  import { Input } from "#lib/components/ui/input/index.js";
  import * as Progress from "#lib/components/ui/progress/index.js";
  import * as Select from "#lib/components/ui/select/index.js";
  import * as Tooltip from "#lib/components/ui/tooltip/index.js";
  import type {
    BookingDetail,
    BookingType,
    BookingWrite,
    OTPPath,
    PaxCategory,
    PassengerInput,
    StaffAccount,
    Stay,
  } from "#lib/types.js";
  import GuestsRooms from "./guests-rooms.svelte";
  import PassengerEditor, {
    blankPassenger,
    type PassengerDocumentUpload,
    type PassengerRow,
  } from "./passenger-editor.svelte";

  const currentYear = new Date().getFullYear();
  const todayInput = localDateInput(new Date());
  const tomorrowInput = (() => {
    const date = new Date();
    date.setDate(date.getDate() + 1);
    return localDateInput(date);
  })();
  const maxStayDate = (() => {
    const date = new Date();
    date.setFullYear(date.getFullYear() + 1);
    return localDateInput(date);
  })();

  let {
    mode,
    initial = null,
    agents,
    stays = [],
    nationalities,
    otpPaths,
    detailHref,
    draftKey = null,
    onSave,
    onReload,
  }: {
    mode: "create" | "edit";
    initial?: BookingDetail | null;
    agents: StaffAccount[];
    stays?: Stay[];
    nationalities: string[];
    otpPaths: OTPPath[];
    detailHref: string | null;
    draftKey?: string | null;
    onSave: (
      body: BookingWrite,
      documents: PassengerDocumentUpload[],
    ) => Promise<void>;
    onReload?: () => Promise<BookingDetail | null>;
  } = $props();

  const reuseAvailable = $derived(otpPaths.includes("reuse"));

  // Mode is fixed for the life of this editor instance; schemas are built once.
  const bookingSchemas = untrack(() =>
    createBookingSchemas({
      currentYear,
      today: todayInput,
      maxStayDate,
      requireBookingType: mode === "create",
      requireIdValue: mode === "create",
    }),
  );

  function localDateInput(date: Date): string {
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, "0");
    const day = String(date.getDate()).padStart(2, "0");
    return `${year}-${month}-${day}`;
  }

  // Date and time are separate controls; the payload needs both.
  function dateInput(value: string | undefined): string {
    return value ? indiaDateTimeInput(value).slice(0, 10) : "";
  }

  function timeInput(value: string | undefined): string {
    return value ? indiaDateTimeInput(value).slice(11, 16) : "";
  }

  function joinDateTime(date: string, time: string): string {
    return date !== "" && time !== "" ? `${date}T${time}` : "";
  }

  function shiftTime(value: string, minutes: number): string {
    const match = /^(\d{2}):(\d{2})$/.exec(value);
    if (!match) return "";
    const total =
      (Number(match[1]) * 60 + Number(match[2]) + minutes + 1440) % 1440;
    return `${String(Math.floor(total / 60)).padStart(2, "0")}:${String(total % 60).padStart(2, "0")}`;
  }

  // Every new booking starts with one typed passenger; the type counts drive the roster.
  function typedPassenger(category: PaxCategory): PassengerRow {
    return { ...blankPassenger(), pax_category: category };
  }

  function twoDecimals(value: number): string {
    return value.toFixed(2);
  }

  function toRow(passenger: BookingDetail["passengers"][number]): PassengerRow {
    return {
      id: passenger.id,
      name: passenger.name,
      gender: passenger.gender,
      birth_year: String(new Date().getFullYear() - passenger.age),
      pax_category: passenger.pax_category,
      tourist_type: passenger.tourist_type,
      nationality: passenger.nationality,
      id_type: passenger.id_type,
      // Identity values are write-only; a blank keeps the stored value.
      id_value: "",
      front: null,
      back: null,
    };
  }

  type FormStart = {
    bookingType: string;
    name: string;
    agentId: string;
    scheduledDate: string;
    scheduledTime: string;
    checkIn: string;
    checkOut: string;
    roomCount: string;
    stayId: string;
    roomId: string;
    whatsapp: string;
    paymentType: string;
    otpPath: string;
    accelerator: string;
    qrZoom: string;
    alertMinutes: string;
    triggerStartDate: string;
    triggerStartTime: string;
    triggerEndDate: string;
    triggerEndTime: string;
    passengers: PassengerRow[];
  };
  type DraftPassenger = Omit<PassengerRow, "front" | "back">;
  type DraftData = Omit<FormStart, "passengers"> & {
    passengers: DraftPassenger[];
  };
  type DraftStatus = "idle" | "saved" | "error";

  function stringOr(value: unknown, fallback: string): string {
    return typeof value === "string" ? value : fallback;
  }

  // Selected image files are kept in IndexedDB; the text draft includes the
  // identity value so a reload restores a complete form.
  function toDraftData(source: FormStart): DraftData {
    const { passengers, ...fields } = source;
    return {
      ...fields,
      passengers: passengers.map((row) => ({
        ...(row.id ? { id: row.id } : {}),
        name: row.name,
        gender: row.gender,
        birth_year: row.birth_year,
        pax_category: row.pax_category,
        tourist_type: row.tourist_type,
        nationality: row.nationality,
        id_type: row.id_type,
        id_value: row.id_value,
      })),
    };
  }

  function draftPassenger(value: unknown): PassengerRow {
    const row =
      typeof value === "object" && value !== null
        ? (value as Record<string, unknown>)
        : {};
    return {
      ...(typeof row.id === "string" && row.id !== "" ? { id: row.id } : {}),
      name: stringOr(row.name, ""),
      gender: stringOr(row.gender, ""),
      birth_year: stringOr(row.birth_year, ""),
      pax_category: stringOr(row.pax_category, ""),
      tourist_type: stringOr(row.tourist_type, ""),
      nationality: stringOr(row.nationality, ""),
      id_type: stringOr(row.id_type, ""),
      id_value: stringOr(row.id_value, ""),
      front: null,
      back: null,
    };
  }

  // Old drafts stored stay/room names; resolve them against the catalog
  // once, discarding names that no longer exist.
  function resolveStayId(name: unknown): string {
    if (typeof name !== "string") return "";
    const key = name.trim().toLowerCase();
    if (key === "") return "";
    return (
      stays.find((stay) => stay.name.trim().toLowerCase() === key)?.id ?? ""
    );
  }

  function resolveRoomId(stayIdValue: string, name: unknown): string {
    if (typeof name !== "string") return "";
    const key = name.trim().toLowerCase();
    if (key === "" || stayIdValue === "") return "";
    const stay = stays.find((candidate) => candidate.id === stayIdValue);
    return (
      stay?.rooms.find((room) => room.name.trim().toLowerCase() === key)?.id ??
      ""
    );
  }

  function draftStayId(draft: DraftData, fallback: string): string {
    if (typeof draft.stayId === "string") return draft.stayId;
    const legacy = (draft as DraftData & { stayName?: unknown }).stayName;
    return typeof legacy === "string" ? resolveStayId(legacy) : fallback;
  }

  function draftRoomId(
    draft: DraftData,
    stayIdValue: string,
    fallback: string,
  ): string {
    if (typeof draft.roomId === "string") return draft.roomId;
    const legacy = (draft as DraftData & { roomName?: unknown }).roomName;
    return typeof legacy === "string"
      ? resolveRoomId(stayIdValue, legacy)
      : fallback;
  }

  function applyDraft(base: FormStart, draft: DraftData): FormStart {
    const passengers = Array.isArray(draft.passengers)
      ? draft.passengers.slice(0, 6).map(draftPassenger)
      : [];
    const stayId = draftStayId(draft, base.stayId);
    const roomId = draftRoomId(draft, stayId, base.roomId);
    return {
      name: stringOr(draft.name, base.name),
      bookingType: stringOr(draft.bookingType, base.bookingType),
      agentId: stringOr(draft.agentId, base.agentId),
      scheduledDate: stringOr(draft.scheduledDate, base.scheduledDate),
      scheduledTime: stringOr(draft.scheduledTime, base.scheduledTime),
      checkIn: stringOr(draft.checkIn, base.checkIn),
      checkOut: stringOr(draft.checkOut, base.checkOut),
      roomCount: stringOr(draft.roomCount, base.roomCount),
      stayId,
      roomId,
      whatsapp: stringOr(draft.whatsapp, base.whatsapp),
      paymentType: stringOr(draft.paymentType, base.paymentType),
      otpPath: stringOr(draft.otpPath, base.otpPath),
      accelerator: stringOr(draft.accelerator, base.accelerator),
      qrZoom: stringOr(draft.qrZoom, base.qrZoom),
      alertMinutes: stringOr(draft.alertMinutes, base.alertMinutes),
      triggerStartDate: stringOr(draft.triggerStartDate, base.triggerStartDate),
      triggerStartTime: stringOr(draft.triggerStartTime, base.triggerStartTime),
      triggerEndDate: stringOr(draft.triggerEndDate, base.triggerEndDate),
      triggerEndTime: stringOr(draft.triggerEndTime, base.triggerEndTime),
      passengers:
        passengers.length > 0
          ? passengers
          : base.passengers.map((row) => ({ ...row })),
    };
  }

  const storageKey = untrack(() => bookingDraftStorageKey(draftKey));

  // The page remounts this editor under a key after a reload, so the
  // initial booking is read once rather than tracked.
  const serverStart: FormStart = untrack(() => ({
    name: initial?.name ?? "",
    bookingType: initial?.booking_type ?? (mode === "create" ? "indian" : ""),
    agentId: initial?.agent_id ?? "",
    scheduledDate: dateInput(initial?.scheduled_at),
    scheduledTime: initial ? timeInput(initial.scheduled_at) : "10:00",
    checkIn: initial ? initial.details.check_in : todayInput,
    checkOut: initial ? initial.details.check_out : tomorrowInput,
    roomCount: String(initial?.details.room_count ?? 1),
    stayId: initial?.details.stay_id ?? "",
    roomId: initial?.details.room_id ?? "",
    whatsapp: initial?.settings.whatsapp_number ?? "",
    paymentType:
      initial?.settings.payment_type ?? (mode === "create" ? "UPI" : ""),
    otpPath: initial?.settings.otp_path ?? "fresh",
    accelerator:
      initial?.settings.phase_2_accelerator !== undefined
        ? twoDecimals(initial.settings.phase_2_accelerator)
        : mode === "create"
          ? "1.50"
          : "",
    qrZoom:
      initial?.settings.qr_zoom !== undefined
        ? String(initial.settings.qr_zoom)
        : mode === "create"
          ? "2.0"
          : "",
    alertMinutes:
      initial?.settings.booking_alert_minutes !== undefined
        ? String(initial.settings.booking_alert_minutes)
        : initial
          ? ""
          : "10",
    triggerStartDate: dateInput(initial?.settings.auto_trigger_start_at),
    triggerStartTime: initial
      ? timeInput(initial.settings.auto_trigger_start_at)
      : shiftTime("10:00", -TRIGGER_WINDOW_MINUTES),
    triggerEndDate: dateInput(initial?.settings.auto_trigger_end_at),
    triggerEndTime: initial
      ? timeInput(initial.settings.auto_trigger_end_at)
      : shiftTime("10:00", TRIGGER_WINDOW_MINUTES),
    passengers: (initial
      ? initial.passengers.map(toRow)
      : [typedPassenger("indian")]) as PassengerRow[],
  }));
  const serverBaselineJSON = JSON.stringify(toDraftData(serverStart));
  const storedDraft = untrack(() => readBookingDraft<DraftData>(storageKey));
  const start = storedDraft
    ? applyDraft(serverStart, storedDraft.data)
    : serverStart;
  const initialStep = storedDraft
    ? Math.min(Math.max(0, Math.trunc(storedDraft.step)), 4)
    : 0;
  const initialPassenger = storedDraft
    ? Math.min(
        Math.max(0, Math.trunc(storedDraft.passenger)),
        Math.max(0, start.passengers.length - 1),
      )
    : 0;
  let lastSavedSignature: string | null = storedDraft
    ? `${initialStep}:${initialPassenger}:${JSON.stringify(toDraftData(start))}`
    : null;
  let draftState = $state<DraftStatus>(storedDraft ? "saved" : "idle");
  let draftPaused = $state(false);
  let draftStatusVisible = $state(false);
  let draftStatusTimer: ReturnType<typeof setTimeout> | undefined;
  let clearOpen = $state(false);

  let name = $state(start.name);
  let bookingType = $state(start.bookingType);
  let agentId = $state(start.agentId);
  let scheduledDate = $state(start.scheduledDate);
  let scheduledTime = $state(start.scheduledTime);
  let checkIn = $state(start.checkIn);
  let checkOut = $state(start.checkOut);
  let roomCount = $state(start.roomCount);
  let stayId = $state(start.stayId);
  let roomId = $state(start.roomId);
  let whatsapp = $state(start.whatsapp);
  let paymentType = $state(start.paymentType);
  let otpPath = $state(start.otpPath);
  let accelerator = $state(start.accelerator);
  let qrZoom = $state(start.qrZoom);
  let alertMinutes = $state(start.alertMinutes);
  let triggerStartDate = $state(start.triggerStartDate);
  let triggerStartTime = $state(start.triggerStartTime);
  let triggerEndDate = $state(start.triggerEndDate);
  let triggerEndTime = $state(start.triggerEndTime);
  let syncedScheduledTime = $state(start.scheduledTime);

  const whatsappForm = createAppForm(() => ({
    defaultValues: {
      settings: { whatsapp_number: start.whatsapp },
    },
  }));
  const whatsappFormValue = whatsappForm.useSelector(
    (state) => state.values.settings.whatsapp_number,
  );

  $effect(() => {
    const value = whatsappFormValue.current;
    if (value !== whatsapp) whatsapp = value;
  });

  let lastWhatsappValue = start.whatsapp;
  $effect(() => {
    if (whatsapp !== lastWhatsappValue) {
      lastWhatsappValue = whatsapp;
      clearApiErrors(whatsappForm, ["settings.whatsapp_number"]);
      clearErrorAt("settings.whatsapp_number");
    }
  });

  function setWhatsapp(value: string): void {
    whatsapp = value;
    whatsappForm.setFieldValue("settings.whatsapp_number", value);
  }

  function syncWhatsappError(message?: string): void {
    whatsappForm.setFieldMeta("settings.whatsapp_number", (meta) => ({
      ...meta,
      isTouched: true,
    }));
    if (message) {
      setFieldError(whatsappForm, "settings.whatsapp_number", message);
    }
  }

  // The trigger date always follows the scheduled date; only the start/end
  // times are editable. This keeps the posted timestamps complete.
  let syncedScheduledDate = $state("");
  $effect(() => {
    const date = scheduledDate;
    if (date === "") {
      if (triggerStartDate !== "" || triggerEndDate !== "") {
        triggerStartDate = "";
        triggerEndDate = "";
        triggerStartTime = "";
        triggerEndTime = "";
      }
      syncedScheduledDate = "";
      return;
    }
    if (date === syncedScheduledDate) return;
    triggerStartDate = date;
    triggerEndDate = date;
    if (triggerStartTime === "") {
      triggerStartTime = shiftTime(scheduledTime, -TRIGGER_WINDOW_MINUTES);
    }
    if (triggerEndTime === "") {
      triggerEndTime = shiftTime(scheduledTime, TRIGGER_WINDOW_MINUTES);
    }
    syncedScheduledDate = date;
  });

  // The trigger window defaults around the scheduled time. Trigger changes
  // never feed back into the schedule.
  $effect(() => {
    const time = scheduledTime;
    if (time === syncedScheduledTime) return;
    syncedScheduledTime = time;
    if (scheduledDate === "" || time === "") {
      triggerStartTime = "";
      triggerEndTime = "";
      return;
    }
    triggerStartTime = shiftTime(time, -TRIGGER_WINDOW_MINUTES);
    triggerEndTime = shiftTime(time, TRIGGER_WINDOW_MINUTES);
    clearErrorAt("settings.auto_trigger_start_at");
    clearErrorAt("settings.auto_trigger_end_at");
  });

  let passengers = $state<PassengerRow[]>(
    start.passengers.map((row) => ({ ...row })),
  );
  let currentPassenger = $state(initialPassenger);

  const hasFiles = $derived(
    passengers.some((row) => row.front !== null || row.back !== null),
  );
  const imageSignature = $derived(
    passengers
      .map(
        (row, index) =>
          `${index}:${row.front ? `${row.front.name}:${row.front.size}:${row.front.lastModified}` : ""}:${row.back ? `${row.back.name}:${row.back.size}:${row.back.lastModified}` : ""}`,
      )
      .join("|"),
  );
  let draftImagesReady = $state(!storageKey || !storedDraft);
  let savedImageSignature: string | null = null;

  // Selected images are binary, so they are restored from IndexedDB after
  // the text draft has been applied.
  onMount(() => {
    if (!storageKey) return;
    if (!storedDraft) {
      void clearDraftImages(storageKey);
      draftImagesReady = true;
      return;
    }
    let active = true;
    void readDraftImages(storageKey).then((images) => {
      if (!active) return;
      for (const image of images) {
        const row = passengers[image.index];
        if (row && row[image.side] === null) row[image.side] = image.file;
      }
      savedImageSignature = imageSignature;
      draftImagesReady = true;
    });
    return () => {
      active = false;
    };
  });

  $effect(() => {
    if (!storageKey || !draftImagesReady || draftPaused) return;
    const signature = imageSignature;
    if (signature === savedImageSignature) return;
    savedImageSignature = signature;
    const images: DraftImage[] = passengers.flatMap((row, index) => {
      const out: DraftImage[] = [];
      if (row.front) out.push({ index, side: "front", file: row.front });
      if (row.back) out.push({ index, side: "back", file: row.back });
      return out;
    });
    void writeDraftImages(storageKey, images);
  });

  const formValues = $derived({
    name,
    booking_type: bookingType,
    agent_id: agentId,
    scheduled_at: joinDateTime(scheduledDate, scheduledTime),
    check_in: checkIn,
    check_out: checkOut,
    room_count: roomCount,
    stay_id: stayId,
    room_id: roomId,
    passengers: passengers.map((row) => ({ ...row })),
    settings: {
      whatsapp_number: whatsapp,
      payment_type: paymentType,
      otp_path: otpPath,
      phase_2_accelerator: accelerator,
      qr_zoom: qrZoom,
      booking_alert_minutes: alertMinutes,
      auto_trigger_start_at: joinDateTime(scheduledDate, triggerStartTime),
      auto_trigger_end_at: joinDateTime(scheduledDate, triggerEndTime),
    },
  });

  $effect(() => {
    const minimum = requiredRoomCount(passengers.length);
    if (Number(roomCount) < minimum) roomCount = String(minimum);
  });
  let fieldErrors = $state<Record<string, string>>({});
  let formError = $state<string | null>(null);
  let conflict = $state<{ kind: "stale" | "started"; message: string } | null>(
    null,
  );
  let submitting = $state(false);

  let prefilledAgentWhatsApp = untrack(() =>
    start.agentId
      ? (agents.find((agent) => agent.id === start.agentId)?.whatsapp_number ??
        "")
      : "",
  );

  function selectAgent(nextId: string): void {
    const next =
      agents.find((agent) => agent.id === nextId)?.whatsapp_number ?? "";
    // Keep a manually entered number; refresh only the agent's own default.
    if (whatsapp.trim() === "" || whatsapp === prefilledAgentWhatsApp) {
      setWhatsapp(next);
      clearErrorAt("settings.whatsapp_number");
    }
    prefilledAgentWhatsApp = next;
  }

  function showDraftSaved(): void {
    draftStatusVisible = true;
    if (draftStatusTimer) clearTimeout(draftStatusTimer);
    draftStatusTimer = setTimeout(() => {
      draftStatusVisible = false;
      draftStatusTimer = undefined;
    }, 3000);
  }

  function hideDraftSaved(): void {
    if (draftStatusTimer) clearTimeout(draftStatusTimer);
    draftStatusTimer = undefined;
    draftStatusVisible = false;
  }

  // The five counters mirror the roster; they are displayed read-only and
  // the derived values are sent as pax_count.
  const paxCounts = $derived.by(() => {
    const counts: Record<(typeof PAX_CATEGORIES)[number], number> = {
      indian: 0,
      foreigner: 0,
      senior_citizen: 0,
      student: 0,
      children: 0,
    };
    for (const passenger of passengers) {
      if (passenger.pax_category in counts) {
        counts[passenger.pax_category as (typeof PAX_CATEGORIES)[number]] += 1;
      }
    }
    return counts;
  });

  const errorFor = (field: string): string | undefined => fieldErrors[field];
  const agentOptions = $derived(
    agents.map((agent) => ({ value: agent.id, label: agent.name })),
  );
  const stayOptions = $derived(
    stays.map((stay) => ({
      value: stay.id,
      label: stay.archived_at ? `${stay.name} (archived)` : stay.name,
      disabled: stay.archived_at !== null && stay.id !== stayId,
    })),
  );
  const selectedStay = $derived(
    stays.find((stay) => stay.id === stayId) ?? null,
  );
  const roomOptions = $derived(
    (selectedStay?.rooms ?? []).map((room) => ({
      value: room.id,
      label: room.archived_at ? `${room.name} (archived)` : room.name,
      disabled: room.archived_at !== null && room.id !== roomId,
    })),
  );
  const selectedRoom = $derived(
    selectedStay?.rooms.find((room) => room.id === roomId) ?? null,
  );
  const stayDisplayName = $derived(
    selectedStay?.name ??
      (stayId !== "" && stayId === serverStart.stayId
        ? (initial?.details.stay_name ?? "")
        : ""),
  );
  const roomDisplayName = $derived(
    selectedRoom?.name ??
      (roomId !== "" && roomId === serverStart.roomId
        ? (initial?.details.room_name ?? "")
        : ""),
  );

  function selectStay(nextId: string): void {
    const rooms = stays.find((stay) => stay.id === nextId)?.rooms ?? [];
    if (roomId !== "" && !rooms.some((room) => room.id === roomId)) {
      roomId = "";
    }
    clearErrorAt("stay_id");
    clearErrorAt("room_id");
  }

  function selectRoom(): void {
    clearErrorAt("room_id");
  }

  function removeAt(index: number): void {
    if (passengers.length <= 1) return;
    passengers = passengers.filter((_, position) => position !== index);
    if (index < currentPassenger) {
      currentPassenger -= 1;
    } else if (currentPassenger >= passengers.length) {
      currentPassenger = passengers.length - 1;
    }
  }

  function autoRoomCount(paxCount: number): string {
    return String(requiredRoomCount(paxCount));
  }

  function addPaxType(category: PaxCategory): void {
    if (submitting || passengers.length >= 6) return;
    if (category === "children" && paxCounts.children >= 4) return;
    passengers = [...passengers, typedPassenger(category)];
    currentPassenger = passengers.length - 1;
    roomCount = autoRoomCount(passengers.length);
    clearStepErrors(2);
  }

  function removePassengerAt(index: number): void {
    if (submitting || passengers.length <= 1) return;
    removeAt(index);
    roomCount = autoRoomCount(passengers.length);
    clearStepErrors(2);
  }

  function removePaxType(category: PaxCategory): void {
    if (submitting || passengers.length <= 1) return;
    let index = -1;
    for (let position = passengers.length - 1; position >= 0; position -= 1) {
      if (passengers[position].pax_category === category) {
        index = position;
        break;
      }
    }
    if (index === -1) return;
    removePassengerAt(index);
  }

  function clearPaxTypes(): void {
    if (submitting) return;
    if (passengers.length === 1 && passengers[0].pax_category === "indian")
      return;
    passengers = [typedPassenger("indian")];
    currentPassenger = 0;
    roomCount = autoRoomCount(1);
    clearStepErrors(2);
  }

  const paymentLabel = $derived(
    paymentType === ""
      ? "Not set"
      : (paymentTypeLabels[paymentType as keyof typeof paymentTypeLabels] ??
          paymentType),
  );
  const otpPathLabel = $derived(
    OTP_PATH_LABELS[otpPath as keyof typeof OTP_PATH_LABELS] ?? otpPath,
  );

  const rosterError = $derived(errorFor("passengers"));
  const paxError = $derived(
    PAX_CATEGORIES.map((key) => errorFor(`pax_count.${key}`)).find(Boolean),
  );

  function passengerComplete(row: PassengerRow): boolean {
    return bookingSchemas.gates.passengers.safeParse({ passengers: [row] })
      .success;
  }

  function filledFieldCount(row: PassengerRow): number {
    const images =
      mode === "create" ? (row.front ? 1 : 0) + (row.back ? 1 : 0) : 0;
    return (
      ROSTER_FIELDS.filter((field) => row[field].trim() !== "").length + images
    );
  }

  function documentErrors(): Record<string, string> {
    if (mode !== "create") return {};
    const errors: Record<string, string> = {};
    passengers.forEach((row, index) => {
      if (!row.front)
        errors[`passengers[${index}].documents.front`] =
          "Attach the front image.";
      if (!row.back)
        errors[`passengers[${index}].documents.back`] =
          "Attach the back image.";
    });
    return errors;
  }

  const bookingComplete = $derived(
    bookingSchemas.gates.booking.safeParse(formValues).success,
  );
  const stayComplete = $derived(
    bookingSchemas.gates.stay.safeParse(formValues).success,
  );
  const passengersComplete = $derived(
    bookingSchemas.gates.passengers.safeParse(formValues).success,
  );
  const documentsComplete = $derived(
    mode !== "create" ||
      passengers.every((row) => row.front !== null && row.back !== null),
  );
  const passengersStepComplete = $derived(
    passengersComplete && documentsComplete,
  );
  const currentPax = $derived(passengers[currentPassenger]);
  const paxProgressFieldCount = $derived(
    ROSTER_FIELDS.length + (mode === "create" ? 2 : 0),
  );
  const fullyFilledPax = $derived(
    passengers.filter((row) => filledFieldCount(row) === paxProgressFieldCount)
      .length,
  );
  const completedPaxPct = $derived(
    passengers.length > 0
      ? Math.round((fullyFilledPax / passengers.length) * 100)
      : 0,
  );
  const settingsFilled = $derived(
    whatsapp.trim() !== "" ||
      paymentType !== "" ||
      accelerator !== "" ||
      qrZoom !== "" ||
      alertMinutes !== "" ||
      joinDateTime(triggerStartDate, triggerStartTime) !== "" ||
      joinDateTime(triggerEndDate, triggerEndTime) !== "",
  );
  const allRequiredComplete = $derived(
    bookingComplete && stayComplete && passengersStepComplete,
  );
  const stepProgress = $derived([
    [
      bookingType !== "",
      name.trim() !== "",
      agentId !== "",
      scheduledDate !== "",
      scheduledTime !== "",
    ].filter(Boolean).length / 5,
    [
      checkIn !== "",
      checkOut !== "",
      roomCount !== "",
      stayId !== "",
      roomId !== "",
    ].filter(Boolean).length / 5,
    passengers.length === 0
      ? 0
      : passengers.reduce(
          (total, row) =>
            total +
            [
              row.name.trim() !== "",
              row.gender !== "",
              row.birth_year.trim() !== "",
              row.pax_category !== "",
              row.tourist_type !== "",
              row.nationality !== "",
              row.id_type !== "",
              row.id_value.trim() !== "",
              row.front !== null,
              row.back !== null,
            ].filter(Boolean).length,
          0,
        ) /
        (passengers.length * paxProgressFieldCount),
    [
      whatsapp.trim() !== "",
      paymentType !== "",
      accelerator.trim() !== "",
      qrZoom.trim() !== "",
      alertMinutes.trim() !== "",
      joinDateTime(triggerStartDate, triggerStartTime) !== "",
      joinDateTime(triggerEndDate, triggerEndTime) !== "",
    ].filter(Boolean).length / 7,
    allRequiredComplete ? 1 : 0,
  ]);
  const bookingError = $derived(
    ["booking_type", "name", "agent_id", "scheduled_at"].some(
      (field) => fieldErrors[field] !== undefined,
    ),
  );
  const stayError = $derived(
    ["check_in", "check_out", "room_count", "stay_id", "room_id"].some(
      (field) => fieldErrors[field] !== undefined,
    ),
  );
  const passengersError = $derived(
    Object.keys(fieldErrors).some(
      (key) =>
        key === "passengers" ||
        key.startsWith("passengers[") ||
        key.startsWith("pax_count."),
    ),
  );
  const settingsError = $derived(
    Object.keys(fieldErrors).some((key) => key.startsWith("settings.")),
  );
  const steps = $derived([
    {
      id: "booking",
      label: "Booking",
      description: "Reservation details and schedule.",
      complete: bookingComplete,
      error: bookingError,
    },
    {
      id: "stay",
      label: "Stay",
      description: "Check-in and check-out are calendar dates.",
      complete: stayComplete,
      error: stayError,
    },
    {
      id: "passengers",
      label: "Passengers",
      description:
        "Switch passengers in the order list, then complete each passenger before continuing.",
      complete: passengersStepComplete,
      error: passengersError,
    },
    {
      id: "settings",
      label: "Settings",
      description: "Trigger times are entered in Asia/Kolkata.",
      complete: settingsFilled,
      error: settingsError,
    },
    {
      id: "review",
      label: "Review",
      description: "Check the booking, then save it.",
      complete: allRequiredComplete,
      error: false,
    },
  ]);

  let currentStep = $state(initialStep);
  let stepHeading = $state<HTMLHeadingElement | null>(null);
  let stepPanel = $state<HTMLElement | null>(null);

  // Review thumbnails are object URLs for the selected files.
  let reviewPreviews = $state<{ front: string | null; back: string | null }[]>(
    [],
  );
  let reviewImageOpen = $state(false);
  let reviewImageSrc = $state<string | null>(null);
  let reviewImageTitle = $state("");

  $effect(() => {
    if (currentStep !== 4 || mode !== "create") {
      reviewPreviews = [];
      return;
    }
    const urls = passengers.map((row) => ({
      front: row.front ? URL.createObjectURL(row.front) : null,
      back: row.back ? URL.createObjectURL(row.back) : null,
    }));
    reviewPreviews = urls;
    return () => {
      for (const url of urls) {
        if (url.front) URL.revokeObjectURL(url.front);
        if (url.back) URL.revokeObjectURL(url.back);
      }
    };
  });

  function showReviewImage(src: string | null, title: string): void {
    if (!src) return;
    reviewImageSrc = src;
    reviewImageTitle = title;
    reviewImageOpen = true;
  }

  const stepGate = $derived([
    bookingComplete,
    stayComplete,
    passengersStepComplete,
    true,
    allRequiredComplete,
  ]);
  const canLeaveStep = $derived(stepGate[currentStep] ?? true);

  function canOpenStep(index: number): boolean {
    return index <= currentStep || (index === currentStep + 1 && canLeaveStep);
  }

  const currentDraftData = $derived<DraftData>(
    toDraftData({
      name,
      bookingType,
      agentId,
      scheduledDate,
      scheduledTime,
      checkIn,
      checkOut,
      roomCount,
      stayId,
      roomId,
      whatsapp,
      paymentType,
      otpPath,
      accelerator,
      qrZoom,
      alertMinutes,
      triggerStartDate,
      triggerStartTime,
      triggerEndDate,
      triggerEndTime,
      passengers,
    }),
  );
  const currentDraftJSON = $derived(JSON.stringify(currentDraftData));
  const isDirty = $derived(currentDraftJSON !== serverBaselineJSON || hasFiles);
  const draftStatusText = $derived(
    draftState === "saved"
      ? "Draft saved"
      : draftState === "error"
        ? "Draft not saved"
        : "",
  );

  // Persist every change locally so a reload restores the form. Identity
  // values are deliberately omitted from the draft.
  $effect(() => {
    if (!storageKey || draftPaused) return;
    const data = currentDraftData;
    const json = currentDraftJSON;
    const step = currentStep;
    const passenger = currentPassenger;
    if (json === serverBaselineJSON && !hasFiles) {
      clearBookingDraft(draftKey);
      if (storageKey) void clearDraftImages(storageKey);
      savedImageSignature = "";
      lastSavedSignature = null;
      draftState = "idle";
      hideDraftSaved();
      return;
    }
    const signature = `${step}:${passenger}:${json}`;
    if (signature === lastSavedSignature) {
      showDraftSaved();
      return;
    }
    if (
      writeBookingDraft(storageKey, {
        version: 1,
        savedAt: new Date().toISOString(),
        step,
        passenger,
        data,
      })
    ) {
      lastSavedSignature = signature;
      draftState = "saved";
      showDraftSaved();
    } else {
      draftState = "error";
      hideDraftSaved();
    }
  });

  const agentName = $derived(
    agents.find((agent) => agent.id === agentId)?.name ?? "",
  );
  const paxBreakdown = $derived(
    PAX_CATEGORIES.filter((key) => paxCounts[key] > 0)
      .map((key) => `${paxCounts[key]} ${paxCategoryLabels[key]}`)
      .join(", "),
  );
  function paxCategoryLabel(category: string): string {
    return category === ""
      ? "No category"
      : (paxCategoryLabels[category as keyof typeof paxCategoryLabels] ??
          category);
  }
  function genderLabel(row: PassengerRow): string {
    return row.gender === ""
      ? "Gender not set"
      : (genderLabels[row.gender as keyof typeof genderLabels] ?? row.gender);
  }
  function ageLabel(row: PassengerRow): string {
    const year = Number(row.birth_year);
    return row.birth_year.trim() !== "" && Number.isFinite(year)
      ? `${currentYear - year} years`
      : "Age not set";
  }
  function touristLabel(row: PassengerRow): string {
    return row.tourist_type === ""
      ? "Not set"
      : (touristTypeLabels[
          row.tourist_type as keyof typeof touristTypeLabels
        ] ?? row.tourist_type);
  }
  function initials(row: PassengerRow): string {
    const parts = row.name.trim().split(/\s+/).filter(Boolean);
    if (parts.length === 0) return "?";
    return (
      parts[0][0] + (parts.length > 1 ? parts[parts.length - 1][0] : "")
    ).toUpperCase();
  }
  const triggerStart = $derived(
    joinDateTime(triggerStartDate, triggerStartTime),
  );
  const triggerEnd = $derived(joinDateTime(triggerEndDate, triggerEndTime));
  const triggerWindowLabel = $derived.by(() => {
    if (triggerStart === "" && triggerEnd === "") return "No automatic trigger";
    if (triggerStart === "" || triggerEnd === "") {
      return triggerStart !== ""
        ? `Starts ${formatIndiaDayTime(toIndiaTimestamp(triggerStart))}`
        : `Ends ${formatIndiaDayTime(toIndiaTimestamp(triggerEnd))}`;
    }
    if (triggerStartDate === triggerEndDate) {
      return `${showDate(triggerStartDate)}, ${triggerStartTime}–${triggerEndTime} IST`;
    }
    return `${formatIndiaDayTime(toIndiaTimestamp(triggerStart))} – ${formatIndiaDayTime(toIndiaTimestamp(triggerEnd))}`;
  });
  const stayDate = new Intl.DateTimeFormat("en-IN", {
    day: "2-digit",
    month: "short",
    year: "numeric",
  });
  function showDate(value: string): string {
    return value === ""
      ? "Not set"
      : stayDate.format(new Date(`${value}T12:00:00`));
  }
  const stayDatesLabel = $derived(
    checkIn !== "" && checkOut !== ""
      ? `${showDate(checkIn)} – ${showDate(checkOut)}`
      : "Not set",
  );
  const stayNights = $derived.by(() => {
    if (checkIn === "" || checkOut === "") return 0;
    const diff = Math.round(
      (Date.parse(`${checkOut}T00:00:00Z`) -
        Date.parse(`${checkIn}T00:00:00Z`)) /
        86_400_000,
    );
    return Number.isFinite(diff) && diff > 0 ? diff : 0;
  });
  const stayNightsLabel = $derived(
    stayNights === 1 ? "1 night" : `${stayNights} nights`,
  );
  const scheduledLabel = $derived(
    scheduledDate !== "" && scheduledTime !== ""
      ? formatIndiaDayTime(
          toIndiaTimestamp(joinDateTime(scheduledDate, scheduledTime)),
        )
      : "Not set",
  );

  function stepForField(key: string): number {
    if (key.startsWith("passengers") || key.startsWith("pax_count.")) return 2;
    if (key.startsWith("settings.")) return 3;
    if (
      ["check_in", "check_out", "room_count", "stay_id", "room_id"].includes(
        key,
      )
    )
      return 1;
    return 0;
  }

  function validateStep(index: number): Record<string, string> {
    const schema = bookingSchemas.stepSchemas[index];
    const errors = zodFieldErrors(schema?.safeParse(formValues).error);
    if (index === 2) Object.assign(errors, documentErrors());
    return errors;
  }

  function validateAll(): Record<string, string> {
    return {
      ...zodFieldErrors(bookingSchemas.full.safeParse(formValues).error),
      ...documentErrors(),
    };
  }

  function clearStepErrors(index: number): void {
    const next = { ...fieldErrors };
    for (const key of Object.keys(next)) {
      if (stepForField(key) === index) delete next[key];
    }
    fieldErrors = next;
  }

  function prefersReducedMotion(): boolean {
    return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  }

  async function goToStep(index: number): Promise<void> {
    const next = Math.max(0, Math.min(index, steps.length - 1));
    if (next === currentStep) return;
    currentStep = next;
    await tick();
    stepHeading?.focus({ preventScroll: true });
    stepPanel?.scrollIntoView({
      block: "start",
      behavior: prefersReducedMotion() ? "auto" : "smooth",
    });
  }

  async function continueStep(): Promise<void> {
    if (submitting) return;
    clearStepErrors(currentStep);
    const errors = validateStep(currentStep);
    if (!canLeaveStep || Object.keys(errors).length > 0) {
      if (Object.keys(errors).length > 0) {
        fieldErrors = { ...fieldErrors, ...errors };
        if (errors["settings.whatsapp_number"]) {
          syncWhatsappError(errors["settings.whatsapp_number"]);
        }
        await focusFirstInvalid(errors);
      }
      return;
    }
    await goToStep(currentStep + 1);
  }

  function backStep(): void {
    void goToStep(currentStep - 1);
  }

  async function resetStep(): Promise<void> {
    if (submitting || currentStep === steps.length - 1) return;
    clearStepErrors(currentStep);
    formError = null;
    if (currentStep === 0) {
      name = "";
      bookingType = mode === "create" ? "indian" : "";
      agentId = "";
      scheduledDate = "";
      scheduledTime = "10:00";
    } else if (currentStep === 1) {
      checkIn = todayInput;
      checkOut = tomorrowInput;
      roomCount = "1";
      stayId = "";
      roomId = "";
      passengers = [typedPassenger("indian")];
      currentPassenger = 0;
      clearStepErrors(2);
    } else if (currentStep === 2) {
      passengers = [typedPassenger("indian")];
      currentPassenger = 0;
      roomCount = autoRoomCount(1);
    } else if (currentStep === 3) {
      setWhatsapp(
        agents.find((agent) => agent.id === agentId)?.whatsapp_number ?? "",
      );
      prefilledAgentWhatsApp = whatsapp;
      paymentType = "UPI";
      accelerator = "1.50";
      qrZoom = "2.0";
      alertMinutes = "10";
      if (scheduledDate !== "") {
        triggerStartDate = scheduledDate;
        triggerEndDate = scheduledDate;
        triggerStartTime = shiftTime(scheduledTime, -TRIGGER_WINDOW_MINUTES);
        triggerEndTime = shiftTime(scheduledTime, TRIGGER_WINDOW_MINUTES);
      } else {
        triggerStartDate = "";
        triggerStartTime = "";
        triggerEndDate = "";
        triggerEndTime = "";
      }
    }
    await tick();
    stepHeading?.focus({ preventScroll: true });
  }

  function clearErrorAt(key: string): void {
    if (fieldErrors[key] === undefined) return;
    const next = { ...fieldErrors };
    delete next[key];
    fieldErrors = next;
  }

  function setErrorAt(key: string, message: string): void {
    fieldErrors = { ...fieldErrors, [key]: message };
  }

  function clearFieldError(event: Event): void {
    const target = event.target;
    if (
      !(target instanceof HTMLInputElement) &&
      !(target instanceof HTMLSelectElement) &&
      !(target instanceof HTMLTextAreaElement)
    ) {
      return;
    }
    const key = target.name;
    if (key === "") return;
    clearErrorAt(key);
  }

  function resetFrom(detail: BookingDetail): void {
    name = detail.name;
    bookingType = detail.booking_type ?? "";
    agentId = detail.agent_id ?? "";
    prefilledAgentWhatsApp = detail.agent_id
      ? (agents.find((agent) => agent.id === detail.agent_id)
          ?.whatsapp_number ?? "")
      : "";
    scheduledDate = dateInput(detail.scheduled_at);
    scheduledTime = timeInput(detail.scheduled_at);
    syncedScheduledDate = scheduledDate;
    syncedScheduledTime = scheduledTime;
    checkIn = detail.details.check_in;
    checkOut = detail.details.check_out;
    roomCount = String(detail.details.room_count);
    stayId = detail.details.stay_id;
    roomId = detail.details.room_id;
    setWhatsapp(detail.settings.whatsapp_number ?? "");
    paymentType = detail.settings.payment_type ?? "";
    otpPath = detail.settings.otp_path ?? "fresh";
    accelerator =
      detail.settings.phase_2_accelerator !== undefined
        ? twoDecimals(detail.settings.phase_2_accelerator)
        : "";
    qrZoom =
      detail.settings.qr_zoom !== undefined
        ? String(detail.settings.qr_zoom)
        : "";
    alertMinutes =
      detail.settings.booking_alert_minutes !== undefined
        ? String(detail.settings.booking_alert_minutes)
        : "";
    triggerStartDate = dateInput(detail.settings.auto_trigger_start_at);
    triggerStartTime = timeInput(detail.settings.auto_trigger_start_at);
    triggerEndDate = dateInput(detail.settings.auto_trigger_end_at);
    triggerEndTime = timeInput(detail.settings.auto_trigger_end_at);
    passengers = detail.passengers.map(toRow);
    currentPassenger = 0;
    fieldErrors = {};
    formError = null;
    conflict = null;
  }

  function buildPayload(): BookingWrite {
    const triggerStart =
      triggerStartTime !== ""
        ? joinDateTime(scheduledDate, triggerStartTime)
        : "";
    const triggerEnd =
      triggerEndTime !== "" ? joinDateTime(scheduledDate, triggerEndTime) : "";
    const roster: PassengerInput[] = passengers.map((row, position) => {
      const input: PassengerInput = {
        position: position + 1,
        name: row.name,
        gender: row.gender as PassengerInput["gender"],
        age: row.birth_year === "" ? NaN : currentYear - Number(row.birth_year),
        pax_category: row.pax_category as PassengerInput["pax_category"],
        tourist_type: row.tourist_type as PassengerInput["tourist_type"],
        nationality: row.nationality,
        id_type: row.id_type as PassengerInput["id_type"],
      };
      if (row.id) {
        input.id = row.id;
      }
      if (row.id_value.trim() !== "") {
        input.id_value = row.id_value;
      }
      return input;
    });
    return {
      name,
      ...(bookingType !== ""
        ? { booking_type: bookingType as BookingType }
        : {}),
      agent_id: agentId,
      scheduled_at: toIndiaTimestamp(
        joinDateTime(scheduledDate, scheduledTime),
      ),
      settings: {
        otp_path: otpPath as BookingWrite["settings"]["otp_path"],
        ...(whatsapp.trim() !== "" ? { whatsapp_number: whatsapp } : {}),
        ...(paymentType !== ""
          ? {
              payment_type:
                paymentType as BookingWrite["settings"]["payment_type"],
            }
          : {}),
        ...(accelerator !== ""
          ? { phase_2_accelerator: Number(accelerator) }
          : {}),
        ...(paymentType === "QR_CODE" && qrZoom !== ""
          ? { qr_zoom: Number(qrZoom) }
          : {}),
        ...(alertMinutes !== ""
          ? { booking_alert_minutes: Number(alertMinutes) }
          : {}),
        ...(triggerStart !== ""
          ? { auto_trigger_start_at: toIndiaTimestamp(triggerStart) }
          : {}),
        ...(triggerEnd !== ""
          ? { auto_trigger_end_at: toIndiaTimestamp(triggerEnd) }
          : {}),
      },
      details: {
        check_in: checkIn,
        check_out: checkOut,
        room_count: Number(roomCount),
        stay_id: stayId,
        room_id: roomId,
      },
      pax_count: { ...paxCounts },
      passengers: roster,
    };
  }

  // Files stay on their row until submit, so a reorder or step change keeps
  // them with the passenger while the payload uses the submitted position.
  function documentUploads(): PassengerDocumentUpload[] {
    return passengers.flatMap((row, index) => {
      const position = index + 1;
      const uploads: PassengerDocumentUpload[] = [];
      if (row.front) uploads.push({ position, side: "front", file: row.front });
      if (row.back) uploads.push({ position, side: "back", file: row.back });
      return uploads;
    });
  }

  async function focusFirstInvalid(
    only?: Record<string, string>,
  ): Promise<void> {
    const source = only ?? fieldErrors;
    const keys = new Set(Object.keys(source));
    const ordered: string[] = [];
    for (const key of FIELD_ORDER) {
      if (keys.has(key)) ordered.push(key);
    }
    for (let index = 0; index < passengers.length; index += 1) {
      for (const field of ROSTER_FIELDS) {
        const key = `passengers[${index}].${field}`;
        if (keys.has(key)) ordered.push(key);
      }
    }
    for (const key of keys) {
      if (!ordered.includes(key)) ordered.push(key);
    }
    if (ordered.length === 0) return;

    const passengerError = ordered.find((key) =>
      /^passengers\[\d+\]/.test(key),
    );
    if (passengerError) {
      const index = Number(
        /^passengers\[(\d+)\]/.exec(passengerError)?.[1] ?? 0,
      );
      currentPassenger = Math.min(index, passengers.length - 1);
    }
    currentStep = stepForField(ordered[0]);
    await tick();
    for (const key of ordered) {
      const selectorKey = key === "check_out" ? "check_in" : key;
      const element = document.querySelector<HTMLElement>(
        `#booking-form [name="${CSS.escape(selectorKey)}"]`,
      );
      if (element) {
        element.focus({ preventScroll: true });
        element.scrollIntoView({
          block: "center",
          behavior: prefersReducedMotion() ? "auto" : "smooth",
        });
        return;
      }
    }
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (submitting) {
      return;
    }
    // Enter on an earlier step continues the wizard; only Review saves.
    if (currentStep !== steps.length - 1) {
      await continueStep();
      return;
    }
    formError = null;
    conflict = null;
    const errors = validateAll();
    fieldErrors = errors;
    if (Object.keys(errors).length > 0) {
      if (errors["settings.whatsapp_number"]) {
        syncWhatsappError(errors["settings.whatsapp_number"]);
      }
      await focusFirstInvalid();
      return;
    }
    submitting = true;
    try {
      await onSave(buildPayload(), documentUploads());
      draftPaused = true;
      clearBookingDraft(draftKey);
      if (storageKey) void clearDraftImages(storageKey);
      savedImageSignature = "";
      lastSavedSignature = null;
      draftState = "idle";
      hideDraftSaved();
    } catch (cause) {
      // Fields must be enabled again before focus can move to one.
      submitting = false;
      // Every rejection keeps the entered values; only the messages change.
      if (cause instanceof ApiError && cause.status === 422) {
        const normalized = normalizeBookingApiFieldErrors(cause.fields);
        fieldErrors = normalized;
        const whatsappMessage = normalized["settings.whatsapp_number"];
        if (whatsappMessage) {
          syncWhatsappError(whatsappMessage);
        }
        await focusFirstInvalid();
      } else if (cause instanceof ApiError && cause.status === 409) {
        conflict =
          cause.code === "stale_revision"
            ? { kind: "stale", message: cause.message }
            : { kind: "started", message: cause.message };
      } else if (cause instanceof ApiError) {
        formError = cause.message;
      } else {
        formError = "Something went wrong. Please try again.";
      }
    } finally {
      submitting = false;
    }
  }

  async function reload(): Promise<void> {
    if (!onReload) {
      return;
    }
    const fresh = await onReload();
    if (fresh) {
      draftPaused = true;
      clearBookingDraft(draftKey);
      if (storageKey) void clearDraftImages(storageKey);
      savedImageSignature = "";
      lastSavedSignature = null;
      draftState = "idle";
      hideDraftSaved();
      resetFrom(fresh);
    }
  }

  function applyStart(source: FormStart): void {
    name = source.name;
    bookingType = source.bookingType;
    agentId = source.agentId;
    prefilledAgentWhatsApp = source.agentId
      ? (agents.find((agent) => agent.id === source.agentId)?.whatsapp_number ??
        "")
      : "";
    scheduledDate = source.scheduledDate;
    scheduledTime = source.scheduledTime;
    syncedScheduledDate = source.scheduledDate;
    syncedScheduledTime = source.scheduledTime;
    checkIn = source.checkIn;
    checkOut = source.checkOut;
    roomCount = source.roomCount;
    stayId = source.stayId;
    roomId = source.roomId;
    setWhatsapp(source.whatsapp);
    paymentType = source.paymentType;
    accelerator = source.accelerator;
    qrZoom = source.qrZoom;
    alertMinutes = source.alertMinutes;
    triggerStartDate = source.triggerStartDate;
    triggerStartTime = source.triggerStartTime;
    triggerEndDate = source.triggerEndDate;
    triggerEndTime = source.triggerEndTime;
    passengers = source.passengers.map((row) => ({ ...row }));
    currentPassenger = 0;
  }

  async function clearDraft(): Promise<void> {
    clearOpen = false;
    hideDraftSaved();
    clearBookingDraft(draftKey);
    if (storageKey) void clearDraftImages(storageKey);
    savedImageSignature = "";
    lastSavedSignature = null;
    applyStart(serverStart);
    fieldErrors = {};
    formError = null;
    conflict = null;
    draftState = "idle";
    currentStep = 0;
    await tick();
    stepHeading?.focus({ preventScroll: true });
    stepPanel?.scrollIntoView({ block: "start" });
  }
</script>

{#snippet infoHint(label: string, text: string)}
  <Tooltip.Provider delayDuration={100}>
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <Button
            {...props}
            type="button"
            variant="ghost"
            size="icon-xs"
            class="-my-1 text-muted-foreground"
            aria-label={`About ${label}`}
          >
            <InfoIcon class="size-3.5" />
          </Button>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content side="top">{text}</Tooltip.Content>
    </Tooltip.Root>
  </Tooltip.Provider>
{/snippet}

<form
  id="booking-form"
  class="mx-auto flex min-h-[calc(100dvh-6rem)] w-full max-w-5xl flex-col"
  novalidate
  onsubmit={submit}
  oninput={clearFieldError}
  aria-busy={submitting || undefined}
>
  {#if conflict}
    <Alert.Root variant="destructive">
      <Alert.Title>
        {conflict.kind === "stale"
          ? "The booking changed"
          : "The booking already started"}
      </Alert.Title>
      <Alert.Description>
        {conflict.message}
        {#if conflict.kind === "stale"}
          Your entered values are kept. Reload to edit the latest version.
        {:else}
          Only CREATED bookings can be edited.
        {/if}
      </Alert.Description>
      <div class="mt-3 flex flex-wrap gap-2">
        {#if conflict.kind === "stale" && onReload}
          <Button type="button" variant="outline" size="sm" onclick={reload}>
            Reload booking
          </Button>
        {/if}
        {#if detailHref}
          <Button type="button" variant="outline" size="sm" href={detailHref}>
            Back to detail
          </Button>
        {/if}
      </div>
    </Alert.Root>
  {/if}

  {#if formError}
    <Alert.Root variant="destructive" class="mt-4">
      <Alert.Title
        >{mode === "create"
          ? "Booking could not be created"
          : "Booking could not be saved"}</Alert.Title
      >
      <Alert.Description>{formError}</Alert.Description>
    </Alert.Root>
  {/if}

  <div bind:this={stepPanel} class="flex-1 scroll-mt-24">
    {#key currentStep}
      <div class="step-enter">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h2
              bind:this={stepHeading}
              tabindex="-1"
              class="text-lg font-semibold outline-none"
            >
              {steps[currentStep].label}
            </h2>
            <p class="mt-1 text-sm text-muted-foreground">
              {steps[currentStep].description}
            </p>
          </div>
          {#if currentStep === 2}
            <div class="flex items-center gap-2">
              <Tooltip.Provider delayDuration={100}>
                <Tooltip.Root>
                  <Tooltip.Trigger>
                    {#snippet child({ props })}
                      <Button
                        {...props}
                        type="button"
                        variant="outline"
                        size="icon"
                        aria-label="Manage guests"
                        onclick={() => goToStep(1)}
                      >
                        <UsersIcon class="size-4" aria-hidden="true" />
                      </Button>
                    {/snippet}
                  </Tooltip.Trigger>
                  <Tooltip.Content>Manage guests</Tooltip.Content>
                </Tooltip.Root>
              </Tooltip.Provider>
              <Progress.ProgressCircle
                class="size-10"
                value={completedPaxPct}
                label={`${fullyFilledPax}/${passengers.length}`}
                aria-label={`${fullyFilledPax} of ${passengers.length} passengers have all fields filled`}
              />
            </div>
          {/if}
        </div>

        <div class="mt-6">
          {#if currentStep === 0}
            <div class="space-y-4">
              <Field.Field data-invalid={errorFor("name") ? "true" : undefined}>
                <Field.Label for="booking-name">Name</Field.Label>
                <Input
                  id="booking-name"
                  name="name"
                  value={name}
                  oninput={(event) => (name = event.currentTarget.value)}
                  autocomplete="off"
                  required
                  disabled={submitting}
                  aria-invalid={errorFor("name") ? "true" : undefined}
                  aria-describedby={errorFor("name")
                    ? "booking-name-error"
                    : undefined}
                />
                <Field.Error
                  id="booking-name-error"
                  errors={errorFor("name")
                    ? [{ message: errorFor("name") }]
                    : []}
                />
              </Field.Field>

              <div class="grid gap-4 sm:grid-cols-2">
                <Field.Field
                  data-invalid={errorFor("booking_type") ? "true" : undefined}
                >
                  <div class="flex items-center gap-1">
                    <Field.Label id="booking-type-label"
                      >Booking type</Field.Label
                    >
                    {@render infoHint(
                      "Booking type",
                      "Classifies the reservation; independent of passenger nationality and category.",
                    )}
                  </div>
                  <div
                    role="radiogroup"
                    aria-labelledby="booking-type-label"
                    aria-describedby={errorFor("booking_type")
                      ? "booking-type-error"
                      : undefined}
                    class="grid grid-cols-2 gap-2"
                    data-invalid={errorFor("booking_type") ? "true" : undefined}
                  >
                    {#each Object.entries(bookingTypeLabels) as [value, label] (value)}
                      <label
                        class="flex h-9 cursor-pointer items-center gap-2 rounded-3xl border px-3 text-sm font-medium transition-colors has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring/40 {bookingType ===
                        value
                          ? 'border-primary/60 bg-primary/15 text-foreground'
                          : 'border-border/60 bg-input/40 text-muted-foreground hover:border-border hover:text-foreground'} {errorFor(
                          'booking_type',
                        )
                          ? 'border-destructive/50'
                          : ''}"
                      >
                        <input
                          type="radio"
                          name="booking_type"
                          {value}
                          bind:group={bookingType}
                          disabled={submitting}
                          aria-describedby={errorFor("booking_type")
                            ? "booking-type-error"
                            : undefined}
                          class="peer sr-only"
                        />
                        <span
                          class="grid size-4 shrink-0 place-items-center rounded-full border {bookingType ===
                          value
                            ? 'border-primary'
                            : 'border-muted-foreground/60'} peer-focus-visible:ring-2 peer-focus-visible:ring-ring/40"
                          aria-hidden="true"
                        >
                          <span
                            class="size-2 rounded-full bg-primary transition-transform {bookingType ===
                            value
                              ? 'scale-100'
                              : 'scale-0'}"
                          ></span>
                        </span>
                        <span>{label}</span>
                      </label>
                    {/each}
                  </div>
                  <Field.Error
                    id="booking-type-error"
                    errors={errorFor("booking_type")
                      ? [{ message: errorFor("booking_type") }]
                      : []}
                  />
                </Field.Field>

                <FormDateTimePicker
                  id="booking-scheduled-at"
                  name="scheduled_at"
                  label="Scheduled at"
                  errors={[{ message: errorFor("scheduled_at") }]}
                  bind:date={scheduledDate}
                  bind:time={scheduledTime}
                  timeLabel="Scheduled at time"
                  disabled={submitting}
                  required
                >
                  {#snippet hint()}
                    {@render infoHint(
                      "Scheduled at",
                      "When the agent is scheduled to do this booking.",
                    )}
                  {/snippet}
                </FormDateTimePicker>
              </div>

              <FormCombobox
                id="booking-agent"
                name="agent_id"
                label="Agent"
                options={agentOptions}
                bind:value={agentId}
                onSelect={selectAgent}
                placeholder="Select agent"
                searchPlaceholder="Search agents…"
                emptyText="No agent found."
                disabled={submitting}
                required
                invalid={errorFor("agent_id") !== undefined}
                errors={[{ message: errorFor("agent_id") }]}
              />
            </div>
          {/if}

          {#if currentStep === 1}
            {@const minStayDate = today(getLocalTimeZone())}
            <div class="grid gap-4 sm:grid-cols-2 md:grid-cols-6">
              <FormDateRangePicker
                class="sm:col-span-2 md:col-span-4"
                id="booking-stay-dates"
                name="check_in"
                label="Stay dates"
                errors={[
                  { message: errorFor("check_in") },
                  { message: errorFor("check_out") },
                ]}
                bind:start={checkIn}
                bind:end={checkOut}
                minValue={minStayDate}
                maxValue={minStayDate.add({ years: 1 })}
                maxDays={3}
                weekStartsOn={1}
                startLabel="Check-in"
                endLabel="Check-out"
                placeholder="Select stay dates"
                endPlaceholder="Select checkout"
                formatDuration={(days) =>
                  days === 1 ? "1 night" : `${days} nights`}
                instructions={{
                  empty: "Select a check-in date, then your checkout date.",
                  partial:
                    "Now select your checkout date — up to 3 nights later.",
                  complete: "Check-out can be at most 3 nights after check-in.",
                }}
                disabled={submitting}
                required
              />

              <Field.Field
                class="sm:col-span-2 md:col-span-2"
                data-invalid={errorFor("room_count") ? "true" : undefined}
              >
                <div class="flex items-center gap-1">
                  <Field.Label for="booking-guests"
                    >Guests &amp; rooms</Field.Label
                  >
                  {@render infoHint(
                    "Guests & rooms",
                    "Set the guest types and rooms. Each guest gets a passenger form; up to 4 children.",
                  )}
                </div>
                <GuestsRooms
                  id="booking-guests"
                  name="room_count"
                  {paxCounts}
                  passengerCount={passengers.length}
                  bind:roomCount
                  disabled={submitting}
                  invalid={errorFor("room_count") !== undefined}
                  describedby={errorFor("room_count")
                    ? "booking-guests-error"
                    : undefined}
                  onAdd={addPaxType}
                  onRemove={removePaxType}
                  onClear={clearPaxTypes}
                />
                <Field.Error
                  id="booking-guests-error"
                  errors={errorFor("room_count")
                    ? [{ message: errorFor("room_count") }]
                    : []}
                />
              </Field.Field>

              <FormCombobox
                class="sm:col-span-1 md:col-span-4"
                id="booking-stay"
                name="stay_id"
                label="Stay"
                options={stayOptions}
                bind:value={stayId}
                onSelect={selectStay}
                placeholder="Select stay"
                searchPlaceholder="Search stays…"
                emptyText="No stay found."
                disabled={submitting}
                required
                invalid={errorFor("stay_id") !== undefined}
                errors={[{ message: errorFor("stay_id") }]}
              />

              <FormCombobox
                class="sm:col-span-1 md:col-span-2"
                id="booking-room"
                name="room_id"
                label="Room"
                options={roomOptions}
                bind:value={roomId}
                onSelect={selectRoom}
                placeholder={stayId === ""
                  ? "Select a stay first"
                  : "Select room"}
                searchPlaceholder="Search rooms…"
                emptyText={stayId === ""
                  ? "Select a stay first."
                  : "No room found."}
                disabled={submitting || stayId === ""}
                required
                invalid={errorFor("room_id") !== undefined}
                errors={[{ message: errorFor("room_id") }]}
              />
            </div>
          {/if}

          {#if currentStep === 2}
            <div class="space-y-4">
              {#if paxError}
                <p class="text-sm text-destructive">{paxError}</p>
              {/if}
              {#if rosterError}
                <Field.Error errors={[{ message: rosterError }]} />
              {/if}

              <Tooltip.Provider delayDuration={100}>
                <div
                  class="flex flex-wrap items-center gap-2"
                  role="list"
                  aria-label="Passenger order"
                >
                  {#each passengers as passenger, index (index)}
                    {@const isCurrent = index === currentPassenger}
                    {@const filled = filledFieldCount(passenger)}
                    {@const filledPct = Math.round(
                      (filled / paxProgressFieldCount) * 100,
                    )}
                    <Badge
                      variant={isCurrent ? "default" : "ghost"}
                      class="h-auto gap-1 rounded-full py-1 pr-1 pl-1 {isCurrent
                        ? 'text-primary-foreground'
                        : 'text-foreground'}"
                      role="listitem"
                    >
                      <button
                        type="button"
                        onclick={() => (currentPassenger = index)}
                        aria-current={isCurrent ? "true" : undefined}
                        aria-label={`Edit PAX ${index + 1}${
                          passenger.name.trim()
                            ? ` - ${passenger.name.trim()}`
                            : ""
                        }; ${filled} of ${paxProgressFieldCount} fields filled`}
                        class="flex min-w-0 items-center gap-2 py-0.5 pr-1 pl-0.5 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:ring-inset"
                      >
                        <Progress.ProgressCircle
                          class="size-6"
                          value={filledPct}
                          label={`${index + 1}`}
                          labelClass="text-[9px] font-semibold tabular-nums"
                          aria-label={`Passenger ${index + 1}: ${filled} of ${paxProgressFieldCount} fields filled`}
                          trackClass={isCurrent
                            ? "text-primary-foreground/25"
                            : "text-border"}
                          progressClass={isCurrent
                            ? "text-primary-foreground"
                            : "text-muted-foreground"}
                        />
                        <span class="max-w-24 truncate text-xs font-medium">
                          {passenger.name.trim() || "New passenger"}
                        </span>
                      </button>
                      <Tooltip.Root>
                        <Tooltip.Trigger>
                          {#snippet child({ props })}
                            <Button
                              {...props}
                              type="button"
                              variant="ghost"
                              size="icon-xs"
                              class="rounded-full {isCurrent
                                ? 'text-primary-foreground/80 hover:bg-primary-foreground/10 hover:text-primary-foreground'
                                : 'text-muted-foreground hover:bg-destructive/10 hover:text-destructive'}"
                              aria-label={passengers.length <= 1
                                ? `Delete PAX ${index + 1} (at least one passenger is required)`
                                : `Delete PAX ${index + 1}`}
                              title={passengers.length <= 1
                                ? "At least one passenger is required"
                                : undefined}
                              disabled={submitting || passengers.length <= 1}
                              onclick={() => removePassengerAt(index)}
                            >
                              <Trash2Icon class="size-3.5" />
                            </Button>
                          {/snippet}
                        </Tooltip.Trigger>
                        <Tooltip.Content>
                          {passengers.length <= 1
                            ? "At least one passenger is required"
                            : `Delete PAX ${index + 1}`}
                        </Tooltip.Content>
                      </Tooltip.Root>
                    </Badge>
                  {/each}
                  <DropdownMenu.Root>
                    <DropdownMenu.Trigger>
                      {#snippet child({ props })}
                        <Button
                          {...props}
                          type="button"
                          variant="outline"
                          size="icon-sm"
                          class="rounded-full"
                          aria-label="Add passenger"
                          title={passengers.length >= 6
                            ? "Maximum 6 passengers"
                            : "Add passenger"}
                          disabled={submitting || passengers.length >= 6}
                        >
                          <PlusIcon class="size-4" aria-hidden="true" />
                        </Button>
                      {/snippet}
                    </DropdownMenu.Trigger>
                    <DropdownMenu.Content align="end" class="w-52">
                      <DropdownMenu.Label>Add passenger</DropdownMenu.Label>
                      {#each PAX_CATEGORIES as category (category)}
                        <DropdownMenu.Item
                          disabled={submitting ||
                            (category === "children" &&
                              paxCounts.children >= 4)}
                          onSelect={() => addPaxType(category)}
                        >
                          {paxCategoryLabels[category]}
                          {#if category === "children"}
                            <span class="ml-auto text-xs text-muted-foreground"
                              >max 4</span
                            >
                          {/if}
                        </DropdownMenu.Item>
                      {/each}
                    </DropdownMenu.Content>
                  </DropdownMenu.Root>
                </div>
              </Tooltip.Provider>

              <div class="overflow-hidden rounded-2xl border border-border/70">
                <div class="p-4 sm:p-5">
                  {#key currentPax}
                    <PassengerEditor
                      index={currentPassenger}
                      bind:row={passengers[currentPassenger]}
                      {nationalities}
                      errors={fieldErrors}
                      disabled={submitting}
                      childrenFull={paxCounts.children >= 4}
                      requireIdValue={mode === "create"}
                      requireDocuments={mode === "create"}
                      onclearerror={clearErrorAt}
                      onfileerror={setErrorAt}
                    />
                  {/key}
                </div>
              </div>
            </div>
          {/if}

          {#if currentStep === 3}
            <div class="grid gap-4 sm:grid-cols-2 md:grid-cols-6">
              <h3 class="text-sm font-semibold sm:col-span-2 md:col-span-6">
                Contact and payment
              </h3>
              <whatsappForm.AppField name="settings.whatsapp_number">
                {#snippet children(field)}
                  <div class="sm:col-span-1 md:col-span-3">
                    <field.Input
                      id="booking-whatsapp"
                      label="WhatsApp number"
                      type="tel"
                      placeholder="+919876543210"
                      autocomplete="off"
                      disabled={submitting}
                    >
                      {#snippet hint()}
                        {@render infoHint(
                          "WhatsApp number",
                          "Overrides the assigned agent's number for this booking. Blank uses the agent's current number.",
                        )}
                      {/snippet}
                    </field.Input>
                  </div>
                {/snippet}
              </whatsappForm.AppField>

              <Field.Field
                class="sm:col-span-1 md:col-span-3"
                data-invalid={errorFor("settings.payment_type")
                  ? "true"
                  : undefined}
              >
                <div class="flex items-center gap-1">
                  <Field.Label for="booking-payment-type"
                    >Payment type</Field.Label
                  >
                  {@render infoHint(
                    "Payment type",
                    "How the payment will be collected. Defaults to UPI.",
                  )}
                </div>
                <Select.Root
                  type="single"
                  value={paymentType}
                  onValueChange={(next) => {
                    paymentType = next ?? "";
                    clearErrorAt("settings.qr_zoom");
                  }}
                >
                  <Select.Trigger
                    id="booking-payment-type"
                    name="settings.payment_type"
                    class="w-full"
                    disabled={submitting}
                    aria-invalid={errorFor("settings.payment_type")
                      ? "true"
                      : undefined}
                    aria-describedby={errorFor("settings.payment_type")
                      ? "booking-payment-type-error"
                      : undefined}
                  >
                    {paymentLabel}
                  </Select.Trigger>
                  <Select.Content>
                    <Select.Item value="" label="Not set">Not set</Select.Item>
                    {#each Object.entries(paymentTypeLabels) as [value, label] (value)}
                      <Select.Item {value} {label}>{label}</Select.Item>
                    {/each}
                  </Select.Content>
                </Select.Root>
                <Field.Error
                  id="booking-payment-type-error"
                  errors={errorFor("settings.payment_type")
                    ? [{ message: errorFor("settings.payment_type") }]
                    : []}
                />
              </Field.Field>

              <h3 class="text-sm font-semibold sm:col-span-2 md:col-span-6">
                Verification
              </h3>

              <Field.Field
                class="sm:col-span-2 md:col-span-3"
                data-invalid={errorFor("settings.otp_path")
                  ? "true"
                  : undefined}
              >
                <div class="flex items-center gap-1">
                  <Field.Label for="booking-otp-path">OTP path</Field.Label>
                  {@render infoHint(
                    "OTP path",
                    "Fresh waits for the verification sent during the run. Reuse prepares a code shortly before the effective start.",
                  )}
                </div>
                <Select.Root
                  type="single"
                  value={otpPath}
                  onValueChange={(next) => {
                    if (next) otpPath = next;
                    clearErrorAt("settings.otp_path");
                  }}
                >
                  <Select.Trigger
                    id="booking-otp-path"
                    name="settings.otp_path"
                    class="w-full"
                    disabled={submitting}
                    aria-invalid={errorFor("settings.otp_path")
                      ? "true"
                      : undefined}
                    aria-describedby={errorFor("settings.otp_path")
                      ? "booking-otp-path-error"
                      : "booking-otp-path-hint"}
                  >
                    {otpPathLabel}
                  </Select.Trigger>
                  <Select.Content>
                    {#each OTP_PATHS as path (path)}
                      <Select.Item
                        value={path}
                        label={OTP_PATH_LABELS[path]}
                        disabled={path === "reuse" && !reuseAvailable}
                      >
                        {OTP_PATH_LABELS[path]}
                      </Select.Item>
                    {/each}
                  </Select.Content>
                </Select.Root>
                <p
                  id="booking-otp-path-hint"
                  class="text-xs text-muted-foreground"
                >
                  {#if otpPath === "reuse" && !reuseAvailable}
                    Saved Reuse is unavailable in this deployment. Choose Fresh
                    before starting the run.
                  {:else if reuseAvailable}
                    Reuse prepares a code about a minute before the effective
                    start.
                  {:else}
                    Reuse needs an approved verification provider and automation
                    consumer.
                  {/if}
                </p>
                <Field.Error
                  id="booking-otp-path-error"
                  errors={errorFor("settings.otp_path")
                    ? [{ message: errorFor("settings.otp_path") }]
                    : []}
                />
              </Field.Field>

              <h3 class="text-sm font-semibold sm:col-span-2 md:col-span-6">
                Automatic trigger
              </h3>

              <Field.Field
                class="sm:col-span-1 md:col-span-2"
                data-invalid={errorFor("settings.phase_2_accelerator")
                  ? "true"
                  : undefined}
              >
                <div class="flex items-center gap-1">
                  <Field.Label for="booking-accelerator"
                    >Phase 2 accelerator</Field.Label
                  >
                  {@render infoHint(
                    "Phase 2 accelerator",
                    "Phase 2 multiplier. Must be between 1.10 and 2.00.",
                  )}
                </div>
                <Input
                  id="booking-accelerator"
                  name="settings.phase_2_accelerator"
                  type="number"
                  min="1.1"
                  max="2"
                  step="0.01"
                  placeholder="1.10 – 2.00"
                  value={accelerator}
                  oninput={(event) => (accelerator = event.currentTarget.value)}
                  onblur={() => {
                    const value = Number(accelerator);
                    if (accelerator.trim() !== "" && Number.isFinite(value)) {
                      accelerator = twoDecimals(value);
                    }
                  }}
                  disabled={submitting}
                  aria-invalid={errorFor("settings.phase_2_accelerator")
                    ? "true"
                    : undefined}
                  aria-describedby={errorFor("settings.phase_2_accelerator")
                    ? "booking-accelerator-error"
                    : undefined}
                />
                <Field.Error
                  id="booking-accelerator-error"
                  errors={errorFor("settings.phase_2_accelerator")
                    ? [{ message: errorFor("settings.phase_2_accelerator") }]
                    : []}
                />
              </Field.Field>

              <Field.Field
                class="sm:col-span-1 md:col-span-2"
                data-invalid={errorFor("settings.qr_zoom") ? "true" : undefined}
              >
                <div class="flex items-center gap-1">
                  <Field.Label for="booking-qr-zoom">QR zoom</Field.Label>
                  {@render infoHint(
                    "QR zoom",
                    "QR size multiplier, used only when payment type is QR code. Must be between 1.1 and 2.0.",
                  )}
                </div>
                <Input
                  id="booking-qr-zoom"
                  name="settings.qr_zoom"
                  type="number"
                  min="1.1"
                  max="2"
                  step="0.1"
                  placeholder="1.1 – 2.0"
                  value={qrZoom}
                  oninput={(event) => (qrZoom = event.currentTarget.value)}
                  disabled={submitting || paymentType !== "QR_CODE"}
                  aria-invalid={errorFor("settings.qr_zoom")
                    ? "true"
                    : undefined}
                  aria-describedby={errorFor("settings.qr_zoom")
                    ? "booking-qr-zoom-error"
                    : undefined}
                />
                <Field.Error
                  id="booking-qr-zoom-error"
                  errors={errorFor("settings.qr_zoom")
                    ? [{ message: errorFor("settings.qr_zoom") }]
                    : []}
                />
              </Field.Field>

              <Field.Field
                class="sm:col-span-2 md:col-span-2"
                data-invalid={errorFor("settings.booking_alert_minutes")
                  ? "true"
                  : undefined}
              >
                <div class="flex items-center gap-1">
                  <Field.Label for="booking-alert-minutes"
                    >Alert minutes</Field.Label
                  >
                  {@render infoHint(
                    "Alert minutes",
                    "Minutes before the trigger start to send the booking alert. Use 0 or more.",
                  )}
                </div>
                <Input
                  id="booking-alert-minutes"
                  name="settings.booking_alert_minutes"
                  type="number"
                  min="0"
                  step="1"
                  placeholder="Minutes before start"
                  value={alertMinutes}
                  oninput={(event) =>
                    (alertMinutes = event.currentTarget.value)}
                  disabled={submitting}
                  aria-invalid={errorFor("settings.booking_alert_minutes")
                    ? "true"
                    : undefined}
                  aria-describedby={errorFor("settings.booking_alert_minutes")
                    ? "booking-alert-minutes-error"
                    : undefined}
                />
                <Field.Error
                  id="booking-alert-minutes-error"
                  errors={errorFor("settings.booking_alert_minutes")
                    ? [{ message: errorFor("settings.booking_alert_minutes") }]
                    : []}
                />
              </Field.Field>

              <FormTimePicker
                class="sm:col-span-1 md:col-span-3"
                id="booking-trigger-start-time"
                name="settings.auto_trigger_start_at"
                label="Auto trigger start"
                aria-label="Auto trigger start time"
                bind:value={triggerStartTime}
                disabled={submitting}
                errorId="booking-trigger-start-error"
                errors={[
                  { message: errorFor("settings.auto_trigger_start_at") },
                ]}
              >
                {#snippet hint()}
                  {@render infoHint(
                    "Auto trigger start",
                    "Start of the trigger window; must be within 5 minutes before the scheduled time. Updates automatically with the schedule.",
                  )}
                {/snippet}
              </FormTimePicker>

              <FormTimePicker
                class="sm:col-span-1 md:col-span-3"
                id="booking-trigger-end-time"
                name="settings.auto_trigger_end_at"
                label="Auto trigger end"
                aria-label="Auto trigger end time"
                bind:value={triggerEndTime}
                disabled={submitting}
                errorId="booking-trigger-end-error"
                errors={[{ message: errorFor("settings.auto_trigger_end_at") }]}
              >
                {#snippet hint()}
                  {@render infoHint(
                    "Auto trigger end",
                    "End of the trigger window; must be within 5 minutes after the scheduled time. Updates automatically with the schedule.",
                  )}
                {/snippet}
              </FormTimePicker>
            </div>
          {/if}

          {#if currentStep === 4}
            {#if !allRequiredComplete}
              <Alert.Root variant="destructive" class="mb-5">
                <Alert.Title>Some details are missing</Alert.Title>
                <Alert.Description>
                  Complete Booking, Stay and Passengers before saving.
                </Alert.Description>
              </Alert.Root>
            {/if}
            <div
              class="divide-y divide-border/60 overflow-hidden rounded-2xl border border-border/70"
            >
              <section aria-labelledby="review-booking-heading">
                <header
                  class="flex flex-wrap items-start justify-between gap-3 px-5 pt-5 pb-3 sm:px-6"
                >
                  <div class="flex items-start gap-3">
                    <span
                      aria-hidden="true"
                      class="mt-0.5 grid size-6 shrink-0 place-items-center rounded-full border border-border/70 bg-background text-[11px] font-medium tabular-nums text-muted-foreground"
                      >1</span
                    >
                    <div>
                      <h4
                        id="review-booking-heading"
                        class="flex items-center gap-2 text-sm font-semibold"
                      >
                        <CalendarDaysIcon
                          class="size-4 text-muted-foreground"
                          aria-hidden="true"
                        />
                        Booking
                      </h4>
                      <p class="mt-0.5 text-xs text-muted-foreground">
                        Agent, schedule and reservation type
                      </p>
                    </div>
                  </div>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    class="-mr-2 h-8 gap-1.5 px-2 text-muted-foreground"
                    onclick={() => goToStep(0)}
                    aria-label="Edit booking details"
                  >
                    <PencilIcon class="size-3.5" />
                    Edit
                  </Button>
                </header>
                <div class="px-5 pb-5 sm:px-6">
                  <h3 class="text-xl font-semibold tracking-tight">
                    {name.trim() === "" ? "Untitled booking" : name}
                  </h3>
                  <p
                    class="mt-1 flex flex-wrap items-center gap-x-2 text-sm text-muted-foreground"
                  >
                    <span>{agentName === "" ? "No agent" : agentName}</span>
                    <span aria-hidden="true">·</span>
                    <span>{scheduledLabel}</span>
                    <span aria-hidden="true">·</span>
                    <span
                      >{bookingType === ""
                        ? "Type not set"
                        : (bookingTypeLabels[
                            bookingType as keyof typeof bookingTypeLabels
                          ] ?? bookingType)}</span
                    >
                  </p>
                  <p
                    class="mt-2 flex items-center gap-1.5 text-xs font-medium {allRequiredComplete
                      ? 'text-foreground'
                      : 'text-destructive'}"
                  >
                    <span
                      class="size-1.5 rounded-full {allRequiredComplete
                        ? 'bg-primary'
                        : 'bg-destructive'}"
                      aria-hidden="true"
                    ></span>
                    {allRequiredComplete ? "Ready to save" : "Needs details"}
                  </p>
                </div>
              </section>

              <section aria-labelledby="review-stay-heading">
                <header
                  class="flex flex-wrap items-start justify-between gap-3 px-5 pt-5 pb-3 sm:px-6"
                >
                  <div class="flex items-start gap-3">
                    <span
                      aria-hidden="true"
                      class="mt-0.5 grid size-6 shrink-0 place-items-center rounded-full border border-border/70 bg-background text-[11px] font-medium tabular-nums text-muted-foreground"
                      >2</span
                    >
                    <div>
                      <h4
                        id="review-stay-heading"
                        class="flex items-center gap-2 text-sm font-semibold"
                      >
                        <BedDoubleIcon
                          class="size-4 text-muted-foreground"
                          aria-hidden="true"
                        />
                        Stay
                      </h4>
                      <p class="mt-0.5 text-xs text-muted-foreground">
                        Dates, rooms and property
                      </p>
                    </div>
                  </div>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    class="-mr-2 h-8 gap-1.5 px-2 text-muted-foreground"
                    onclick={() => goToStep(1)}
                    aria-label="Edit stay details"
                  >
                    <PencilIcon class="size-3.5" />
                    Edit
                  </Button>
                </header>
                <dl
                  class="grid gap-4 px-5 pb-5 sm:grid-cols-2 sm:px-6 lg:grid-cols-5"
                >
                  <div class="sm:col-span-2">
                    <dt
                      class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
                    >
                      Stay dates
                    </dt>
                    <dd
                      class="mt-1 flex flex-wrap items-center gap-2 text-sm font-medium"
                    >
                      <span
                        class={checkIn === "" || checkOut === ""
                          ? "text-muted-foreground"
                          : ""}>{stayDatesLabel}</span
                      >
                      {#if stayNights > 0}
                        <span
                          class="rounded-full bg-primary/15 px-2 py-0.5 text-[11px] font-medium text-foreground"
                          >{stayNightsLabel}</span
                        >
                      {/if}
                      {#if selectedStay?.archived_at}
                        <Badge variant="outline">Stay archived</Badge>
                      {/if}
                      {#if selectedRoom?.archived_at}
                        <Badge variant="outline">Room archived</Badge>
                      {/if}
                    </dd>
                  </div>
                  <div>
                    <dt
                      class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
                    >
                      Rooms
                    </dt>
                    <dd class="mt-1 text-sm">
                      {roomCount}
                      {roomCount === "1" ? "room" : "rooms"}
                    </dd>
                  </div>
                  <div>
                    <dt
                      class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
                    >
                      Stay
                    </dt>
                    <dd class="mt-1 text-sm break-words">
                      {stayDisplayName === ""
                        ? "No stay selected"
                        : stayDisplayName}
                    </dd>
                  </div>
                  <div>
                    <dt
                      class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
                    >
                      Room
                    </dt>
                    <dd class="mt-1 text-sm break-words">
                      {roomDisplayName === ""
                        ? "No room selected"
                        : roomDisplayName}
                    </dd>
                  </div>
                </dl>
              </section>

              <section aria-labelledby="review-passengers-heading">
                <header
                  class="flex flex-wrap items-start justify-between gap-3 px-5 pt-5 pb-3 sm:px-6"
                >
                  <div class="flex items-start gap-3">
                    <span
                      aria-hidden="true"
                      class="mt-0.5 grid size-6 shrink-0 place-items-center rounded-full border border-border/70 bg-background text-[11px] font-medium tabular-nums text-muted-foreground"
                      >3</span
                    >
                    <div>
                      <h4
                        id="review-passengers-heading"
                        class="flex items-center gap-2 text-sm font-semibold"
                      >
                        <UsersIcon
                          class="size-4 text-muted-foreground"
                          aria-hidden="true"
                        />
                        Passengers
                      </h4>
                      <p class="mt-0.5 text-xs text-muted-foreground">
                        Roster, identity and documents
                      </p>
                    </div>
                  </div>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    class="-mr-2 h-8 gap-1.5 px-2 text-muted-foreground"
                    onclick={() => goToStep(2)}
                    aria-label="Edit passengers"
                  >
                    <PencilIcon class="size-3.5" />
                    Edit
                  </Button>
                </header>
                <div class="px-5 pb-5 sm:px-6">
                  <div
                    class="flex flex-wrap items-baseline gap-x-2 gap-y-1 pb-4"
                  >
                    <p class="text-sm font-medium">
                      {passengers.length}
                      {passengers.length === 1 ? "passenger" : "passengers"}
                    </p>
                    <p class="text-xs text-muted-foreground">
                      {paxBreakdown === "" ? "No categories" : paxBreakdown}
                    </p>
                  </div>
                  <div class="grid gap-3">
                    {#each passengers as passenger, index (index)}
                      {@const preview = reviewPreviews[index]}
                      {@const idType =
                        passenger.id_type === ""
                          ? "ID type not set"
                          : (idTypeLabels[
                              passenger.id_type as keyof typeof idTypeLabels
                            ] ?? passenger.id_type)}
                      {@const idValue = passenger.id_value.trim()}
                      <article
                        class="rounded-xl border border-border/60 bg-muted/10 p-4 sm:p-5"
                      >
                        <div
                          class="flex flex-wrap items-start justify-between gap-3"
                        >
                          <div class="flex min-w-0 items-center gap-3">
                            <span
                              aria-hidden="true"
                              class="grid size-10 shrink-0 place-items-center rounded-full bg-secondary text-xs font-semibold tracking-wide text-secondary-foreground uppercase"
                            >
                              {initials(passenger)}
                            </span>
                            <div class="min-w-0">
                              <p class="truncate text-base font-semibold">
                                {passenger.name.trim() === ""
                                  ? `Passenger ${index + 1}`
                                  : passenger.name}
                              </p>
                              <p class="mt-0.5 text-xs text-muted-foreground">
                                {genderLabel(passenger)} · {ageLabel(passenger)}
                                · {passenger.nationality === ""
                                  ? "Nationality not set"
                                  : passenger.nationality}
                              </p>
                            </div>
                          </div>
                          <Badge variant="secondary"
                            >{paxCategoryLabel(passenger.pax_category)}</Badge
                          >
                        </div>
                        <div
                          class="mt-4 grid gap-5 md:grid-cols-[minmax(0,0.85fr)_minmax(0,1.15fr)] md:gap-6"
                        >
                          <dl class="grid content-start gap-3">
                            <div>
                              <dt
                                class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
                              >
                                Tourist type
                              </dt>
                              <dd class="mt-1 text-sm">
                                {touristLabel(passenger)}
                              </dd>
                            </div>
                            <div>
                              <dt
                                class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
                              >
                                Identity
                              </dt>
                              <dd
                                class="mt-1 flex flex-wrap items-baseline gap-x-2 gap-y-1"
                              >
                                <span class="text-sm">{idType}</span>
                                {#if idValue !== ""}
                                  <span
                                    class="font-mono text-sm tracking-wide break-all"
                                    >{idValue}</span
                                  >
                                {:else if mode === "edit"}
                                  <span class="text-sm text-muted-foreground"
                                    >Stored value kept</span
                                  >
                                {:else}
                                  <span class="text-sm text-muted-foreground"
                                    >No value</span
                                  >
                                {/if}
                              </dd>
                            </div>
                          </dl>
                          {#if mode === "create"}
                            <div class="grid grid-cols-2 gap-3">
                              {#each [{ side: "front", label: "Front" }, { side: "back", label: "Back" }] as image (image.side)}
                                {@const url =
                                  image.side === "front"
                                    ? preview?.front
                                    : preview?.back}
                                <figure class="min-w-0">
                                  {#if url}
                                    <button
                                      type="button"
                                      class="group relative block w-full overflow-hidden rounded-lg border border-border/60 bg-background outline-none transition-colors hover:border-border focus-visible:ring-2 focus-visible:ring-ring/40"
                                      onclick={() =>
                                        showReviewImage(
                                          url,
                                          `${image.label} image · ${passenger.name.trim() || `Passenger ${index + 1}`}`,
                                        )}
                                      aria-label={`View ${image.label.toLowerCase()} image for ${passenger.name.trim() || `passenger ${index + 1}`}`}
                                    >
                                      <img
                                        src={url}
                                        alt={`${image.label} identity image`}
                                        class="aspect-[1.6/1] w-full object-contain"
                                      />
                                      <span
                                        class="pointer-events-none absolute top-1.5 right-1.5 grid size-6 place-items-center rounded-full bg-background/85 text-foreground shadow-sm backdrop-blur-sm"
                                      >
                                        <EyeIcon
                                          class="size-3.5"
                                          aria-hidden="true"
                                        />
                                      </span>
                                      <span
                                        class="pointer-events-none absolute inset-x-0 bottom-0 flex items-center justify-between bg-gradient-to-t from-background/90 via-background/50 to-transparent px-2 pt-8 pb-1.5 text-[11px] font-medium opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100"
                                      >
                                        <span>{image.label}</span>
                                        <span>View</span>
                                      </span>
                                    </button>
                                  {:else}
                                    <div
                                      class="grid aspect-[1.6/1] place-items-center rounded-lg border border-dashed border-border/70 text-xs text-muted-foreground"
                                    >
                                      {image.label} missing
                                    </div>
                                  {/if}
                                  <figcaption
                                    class="mt-1.5 text-[11px] text-muted-foreground"
                                  >
                                    {image.label} image
                                  </figcaption>
                                </figure>
                              {/each}
                            </div>
                          {/if}
                        </div>
                      </article>
                    {/each}
                  </div>
                </div>
              </section>

              <section aria-labelledby="review-settings-heading">
                <header
                  class="flex flex-wrap items-start justify-between gap-3 px-5 pt-5 pb-3 sm:px-6"
                >
                  <div class="flex items-start gap-3">
                    <span
                      aria-hidden="true"
                      class="mt-0.5 grid size-6 shrink-0 place-items-center rounded-full border border-border/70 bg-background text-[11px] font-medium tabular-nums text-muted-foreground"
                      >4</span
                    >
                    <div>
                      <h4
                        id="review-settings-heading"
                        class="flex items-center gap-2 text-sm font-semibold"
                      >
                        <SlidersHorizontalIcon
                          class="size-4 text-muted-foreground"
                          aria-hidden="true"
                        />
                        Settings
                      </h4>
                      <p class="mt-0.5 text-xs text-muted-foreground">
                        Payment, messaging and automation
                      </p>
                    </div>
                  </div>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    class="-mr-2 h-8 gap-1.5 px-2 text-muted-foreground"
                    onclick={() => goToStep(3)}
                    aria-label="Edit settings"
                  >
                    <PencilIcon class="size-3.5" />
                    Edit
                  </Button>
                </header>
                <div class="space-y-4 px-5 pb-5 sm:px-6">
                  <div class="space-y-2">
                    <h5
                      class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
                    >
                      Payment and messaging
                    </h5>
                    <dl class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                      <div>
                        <dt class="text-xs text-muted-foreground">Payment</dt>
                        <dd class="mt-0.5 text-sm">
                          {paymentType === "" ? "Not set" : paymentLabel}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-xs text-muted-foreground">WhatsApp</dt>
                        <dd class="mt-0.5 text-sm break-words">
                          {whatsapp.trim() === "" ? "Agent default" : whatsapp}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-xs text-muted-foreground">
                          Phase 2 accelerator
                        </dt>
                        <dd class="mt-0.5 text-sm">
                          {accelerator === "" ? "Default" : accelerator}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-xs text-muted-foreground">QR zoom</dt>
                        <dd class="mt-0.5 text-sm">
                          {paymentType === "QR_CODE"
                            ? qrZoom === ""
                              ? "Default"
                              : qrZoom
                            : "Not used"}
                        </dd>
                      </div>
                    </dl>
                  </div>
                  <div class="space-y-2 border-t border-border/60 pt-4">
                    <h5
                      class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
                    >
                      Automation
                    </h5>
                    <dl class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                      <div>
                        <dt class="text-xs text-muted-foreground">
                          Booking alert
                        </dt>
                        <dd class="mt-0.5 text-sm">
                          {alertMinutes === ""
                            ? "No alert"
                            : `${alertMinutes} min`}
                        </dd>
                      </div>
                      <div>
                        <dt class="text-xs text-muted-foreground">
                          Automatic trigger
                        </dt>
                        <dd class="mt-0.5 text-sm">{triggerWindowLabel}</dd>
                      </div>
                      <div>
                        <dt class="text-xs text-muted-foreground">OTP path</dt>
                        <dd class="mt-0.5 text-sm">{otpPathLabel}</dd>
                      </div>
                    </dl>
                  </div>
                </div>
              </section>
            </div>

            <Dialog.Root bind:open={reviewImageOpen}>
              <Dialog.Content class="sm:max-w-3xl">
                <Dialog.Header>
                  <Dialog.Title>{reviewImageTitle}</Dialog.Title>
                </Dialog.Header>
                {#if reviewImageSrc}
                  <img
                    src={reviewImageSrc}
                    alt={reviewImageTitle}
                    class="max-h-[70vh] w-full rounded-lg border object-contain"
                  />
                {/if}
              </Dialog.Content>
            </Dialog.Root>
          {/if}
        </div>
      </div>
    {/key}
  </div>

  <div class="sticky bottom-0 z-20 mt-8 overflow-hidden bg-background py-2.5">
    <div class="absolute inset-x-0 top-0 flex gap-1.5" aria-hidden="true">
      {#each steps as step, index (step.id)}
        <Progress.Root
          value={(stepProgress[index] ?? 0) * 100}
          class={index > currentStep
            ? "h-0.5 bg-border [&_[data-slot=progress-indicator]]:rounded-full [&_[data-slot=progress-indicator]]:bg-muted-foreground/40"
            : "h-0.5 bg-border [&_[data-slot=progress-indicator]]:rounded-full"}
        />
      {/each}
    </div>
    <div class="flex flex-col gap-2 lg:flex-row lg:items-center lg:gap-4">
      <nav aria-label="Form steps" class="min-w-0 lg:flex-1">
        <ol class="grid grid-cols-5 gap-1 sm:flex sm:items-center sm:gap-0">
          {#each steps as step, index (step.id)}
            {@const isCurrent = index === currentStep}
            {@const isComplete = step.complete}
            {@const canOpen = canOpenStep(index)}
            <li class="flex min-w-0 sm:items-center">
              {#if index > 0}
                <span
                  class="mx-1.5 hidden h-px w-3 shrink-0 bg-border sm:block"
                  aria-hidden="true"
                ></span>
              {/if}
              <button
                type="button"
                onclick={() => goToStep(index)}
                disabled={!canOpen}
                aria-current={isCurrent ? "step" : undefined}
                aria-label={`Step ${index + 1} of ${steps.length}: ${step.label}${
                  isCurrent ? ", current" : ""
                }${step.error ? ", has errors" : isComplete ? ", complete" : ""}`}
                title={!canOpen
                  ? "Complete this step to continue"
                  : isCurrent
                    ? undefined
                    : step.label}
                class="group flex w-full flex-col items-center gap-1 rounded-lg px-1 py-1 outline-none focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-40 sm:w-auto sm:flex-row sm:gap-1.5"
              >
                <span
                  class="relative grid size-6 place-items-center rounded-full border text-[10px] font-medium tabular-nums transition-colors {isCurrent
                    ? 'border-primary bg-primary text-primary-foreground'
                    : isComplete
                      ? 'border-primary/40 bg-primary/10 text-foreground'
                      : 'border-border bg-background text-muted-foreground group-hover:border-muted-foreground/40 group-hover:text-foreground'} {step.error
                    ? 'border-destructive/60'
                    : ''}"
                >
                  {#if isComplete && !isCurrent}
                    <CheckIcon class="size-3" aria-hidden="true" />
                  {:else}
                    {index + 1}
                  {/if}
                  {#if step.error}
                    <span
                      class="absolute -top-0.5 -right-0.5 size-1.5 rounded-full bg-destructive ring-2 ring-background"
                      aria-hidden="true"
                    ></span>
                  {/if}
                </span>
                {#if isCurrent}
                  <span
                    class="max-w-full truncate text-center text-[10px] leading-tight font-medium text-foreground sm:text-[11px]"
                  >
                    {step.label}
                  </span>
                {/if}
              </button>
            </li>
          {/each}
        </ol>
      </nav>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex min-w-0 items-center gap-1.5">
          <span
            class="flex items-center gap-1.5 text-[11px]"
            aria-hidden="true"
          >
            {#if draftState === "error"}
              <span class="text-destructive">Draft not saved</span>
            {:else if draftStatusVisible}
              <span
                class="size-1.5 rounded-full bg-emerald-500 sm:hidden dark:bg-emerald-400"
                aria-hidden="true"
              ></span>
              <span
                class="hidden items-center gap-1.5 text-emerald-600 sm:flex dark:text-emerald-400"
              >
                <CheckIcon class="size-3" />
                Draft saved
              </span>
            {/if}
          </span>
          <span class="sr-only" aria-live="polite">{draftStatusText}</span>
        </div>
        <div class="flex items-center gap-2 max-lg:ml-auto">
          {#if isDirty || currentStep < steps.length - 1}
            <ButtonGroup aria-label="Editing actions">
              {#if isDirty}
                <Tooltip.Provider delayDuration={100}>
                  <Tooltip.Root>
                    <Tooltip.Trigger>
                      {#snippet child({ props })}
                        <Button
                          {...props}
                          type="button"
                          variant="ghost"
                          size="icon"
                          class="text-destructive hover:bg-destructive/10 hover:text-destructive"
                          aria-label="Discard changes"
                          disabled={submitting}
                          onclick={() => (clearOpen = true)}
                        >
                          <Trash2Icon class="size-4" aria-hidden="true" />
                        </Button>
                      {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content>Discard changes</Tooltip.Content>
                  </Tooltip.Root>
                </Tooltip.Provider>
              {/if}
              {#if currentStep < steps.length - 1}
                <Tooltip.Provider delayDuration={100}>
                  <Tooltip.Root>
                    <Tooltip.Trigger>
                      {#snippet child({ props })}
                        <Button
                          {...props}
                          type="button"
                          variant="ghost"
                          size="icon"
                          class="text-muted-foreground"
                          onclick={resetStep}
                          disabled={submitting}
                          aria-label={`Reset ${steps[currentStep].label.toLowerCase()} step`}
                        >
                          <RotateCcwIcon class="size-4" aria-hidden="true" />
                        </Button>
                      {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content>
                      Reset {steps[currentStep].label.toLowerCase()} step
                    </Tooltip.Content>
                  </Tooltip.Root>
                </Tooltip.Provider>
              {/if}
            </ButtonGroup>
          {/if}
          <ButtonGroup aria-label="Step navigation">
            {#if currentStep > 0}
              <Tooltip.Provider delayDuration={100}>
                <Tooltip.Root>
                  <Tooltip.Trigger>
                    {#snippet child({ props })}
                      <Button
                        {...props}
                        type="button"
                        variant="outline"
                        size="icon"
                        aria-label="Back"
                        onclick={backStep}
                        disabled={submitting}
                      >
                        <ArrowLeftIcon class="size-4" aria-hidden="true" />
                      </Button>
                    {/snippet}
                  </Tooltip.Trigger>
                  <Tooltip.Content>Back</Tooltip.Content>
                </Tooltip.Root>
              </Tooltip.Provider>
            {/if}
            {#if currentStep === steps.length - 1}
              <Tooltip.Provider delayDuration={100}>
                <Tooltip.Root>
                  <Tooltip.Trigger>
                    {#snippet child({ props })}
                      <Button
                        {...props}
                        type="submit"
                        size="icon"
                        disabled={submitting}
                        aria-label={submitting
                          ? "Saving booking"
                          : mode === "create"
                            ? "Create booking"
                            : "Save changes"}
                      >
                        {#if submitting}
                          <LoaderCircleIcon
                            class="size-4 animate-spin"
                            aria-hidden="true"
                          />
                        {:else if mode === "create"}
                          <CheckIcon class="size-4" aria-hidden="true" />
                        {:else}
                          <SaveIcon class="size-4" aria-hidden="true" />
                        {/if}
                      </Button>
                    {/snippet}
                  </Tooltip.Trigger>
                  <Tooltip.Content>
                    {submitting
                      ? "Saving booking"
                      : mode === "create"
                        ? "Create booking"
                        : "Save changes"}
                  </Tooltip.Content>
                </Tooltip.Root>
              </Tooltip.Provider>
            {:else}
              <Tooltip.Provider delayDuration={100}>
                <Tooltip.Root>
                  <Tooltip.Trigger>
                    {#snippet child({ props })}
                      <Button
                        {...props}
                        type="submit"
                        size="icon"
                        disabled={submitting || !canLeaveStep}
                        class={!canLeaveStep
                          ? "bg-muted text-muted-foreground hover:bg-muted"
                          : undefined}
                        aria-label={!canLeaveStep
                          ? "Fill the required fields in this step"
                          : `Continue to ${steps[currentStep + 1].label}`}
                        title={!canLeaveStep
                          ? "Fill the required fields in this step"
                          : undefined}
                      >
                        <ArrowRightIcon class="size-4" aria-hidden="true" />
                      </Button>
                    {/snippet}
                  </Tooltip.Trigger>
                  <Tooltip.Content>
                    {!canLeaveStep
                      ? "Fill the required fields in this step"
                      : `Continue to ${steps[currentStep + 1].label}`}
                  </Tooltip.Content>
                </Tooltip.Root>
              </Tooltip.Provider>
            {/if}
          </ButtonGroup>
        </div>
      </div>
    </div>
  </div>

  <AlertDialog.Root bind:open={clearOpen}>
    <AlertDialog.Content>
      <AlertDialog.Header>
        <AlertDialog.Title>Discard changes?</AlertDialog.Title>
        <AlertDialog.Description>
          This discards your unsaved changes and restores
          {mode === "edit" ? "the saved booking" : "a fresh form"}. It also
          removes the draft saved in this browser. This cannot be undone.
        </AlertDialog.Description>
      </AlertDialog.Header>
      <AlertDialog.Footer>
        <AlertDialog.Cancel>
          <PencilIcon class="size-4" aria-hidden="true" />
          Keep editing
        </AlertDialog.Cancel>
        <AlertDialog.Action variant="destructive" onclick={clearDraft}>
          <Trash2Icon class="size-4" aria-hidden="true" />
          Discard changes
        </AlertDialog.Action>
      </AlertDialog.Footer>
    </AlertDialog.Content>
  </AlertDialog.Root>
</form>

<style>
  .step-enter {
    animation: step-in 180ms cubic-bezier(0.16, 1, 0.3, 1) both;
  }

  @keyframes step-in {
    from {
      opacity: 0;
      transform: translateY(4px);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .step-enter {
      animation: none;
    }
  }
</style>
