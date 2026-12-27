<script setup lang="ts">
import { computed, ref } from 'vue';
import { taskApi, type TaskRecord } from '../api/tasks';
import { managerApi } from '../api/manager';
import { taskCardState } from '../utils/session-presentation';
import { availableLocales, getMessagesForLocale, listSeparator, t } from '../i18n';
import PublishedArtifacts from './PublishedArtifacts.vue';
import TaskStepProgress from './TaskStepProgress.vue';

const props = defineProps<{ workspace: string; task: TaskRecord; canRevise?: boolean }>();
const emit = defineEmits<{ revise: [file?: string]; changed: []; details: [id?: string] }>();
const card = computed(() => props.task.card);
const pending = computed(() => props.task.execution.required_actions?.[0]);
const presentation = computed(() => taskCardState(props.task));
const submitted = computed(() => card.value?.state === 'review' || card.value?.state === 'delivered');
const files = computed(() => {
  const seen = new Set<string>();
  return (card.value?.files || []).filter(file => {
    const key = JSON.stringify([file.edition, file.name, file.version || file.artifact_id]);
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
});
const current = computed(() => files.value.filter(file => file.edition === card.value?.edition));
const progress = computed(() => props.task.reported_progress);
const defaultPlanSummaries = computed(() => new Set([
  t('tasks.card.defaultPlanSummary'),
  ...availableLocales.value.map(opt => getMessagesForLocale(opt.code)['tasks.card.defaultPlanSummary']),
]));
const reportedSummary = computed(() => {
  const summary = progress.value?.summary?.trim() || '';
  return defaultPlanSummaries.value.has(summary) ? '' : summary;
});
const completed = computed(() => progress.value?.steps.filter(step => step.status === 'done') || []);
const plan = computed(() => {
  const source = progress.value || card.value?.progress;
  if (!source?.steps?.length) return null;
  // Plan rows have their own status labels; the observed summary belongs above.
  return { ...source, summary: '' };
});
const facts = computed(() => {
  const entries: string[] = [];
  if (current.value.length) entries.push(t('tasks.card.facts.publishedFiles', { count: current.value.length }));
  if (submitted.value) entries.push(card.value?.state === 'review' ? t('tasks.card.facts.review') : t('tasks.card.facts.delivered'));
  else if (card.value?.state === 'awaiting_files') entries.push(t('tasks.card.facts.awaitingFiles'));
  else if (card.value?.state === 'stopped') entries.push(t('tasks.card.facts.stopped'));
  return entries;
});
const history = computed(() => {
  const editions = new Map<number, typeof current.value>();
  for (const file of files.value) {
    if (!file.edition || file.edition === card.value?.edition) continue;
    const files = editions.get(file.edition) || [];
    files.push(file);
    editions.set(file.edition, files);
  }
  return Array.from(editions, ([edition, files]) => ({ edition, files }));
});
const canCancel = computed(() => props.canRevise && props.task.inline && !props.task.card_facts_only && card.value && ['working', 'awaiting_files', 'review'].includes(card.value.state));
const busy = ref(false);

function supportingFileURL(fileID: string) {
  return '/api/v1/workspaces/' + encodeURIComponent(props.workspace) + '/tasks/' +
    encodeURIComponent(props.task.task_id) + '/artifacts/' + encodeURIComponent(fileID) + '/content?download=1';
}
const error = ref('');

async function apply(action: () => Promise<unknown>) {
  if (busy.value) return;
  busy.value = true;
  error.value = '';
  try {
    await action();
    emit('changed');
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : t('tasks.card.error.updateFailed');
  } finally {
    busy.value = false;
  }
}

function decide(state: 'delivered' | 'stopped') {
  const edition = card.value?.edition;
  if (edition) void apply(() => taskApi.decide(props.workspace, props.task.task_id, edition, state));
}

function answer(confirmed: boolean) {
  const request = pending.value;
  const session = props.task.session_id || props.task.source.chat_session_id;
  if (request?.type === 'confirmation' && session && props.task.accepts_input) {
    void apply(() => managerApi.confirm(props.workspace, session, request.request_id, confirmed));
  }
}
</script>

<template>
  <section v-if="card" class="task-card" :data-task-card="task.task_id" :aria-label="card.title">
    <header>
      <div>
        <small>{{ task.planning_state === 'planned' ? t('tasks.card.mode.planned') : task.inline ? t('tasks.card.mode.inline') : t('tasks.card.mode.background') }} · {{ t('tasks.card.edition', { edition: card.edition }) }}</small>
        <h3>{{ card.title }}</h3>
      </div>
      <span class="state" :data-state="presentation.state">{{ presentation.label }}</span>
    </header>
    <div v-if="task.planning_state !== 'planned' && task.planning_state !== 'canceled'" class="card-progress">
      <details v-if="submitted || card.state === 'stopped'">
        <summary><strong>{{ t('tasks.card.section.executionRecord') }}</strong><span>{{ facts.join(' · ') }}</span></summary>
        <p v-if="reportedSummary" class="facts">{{ reportedSummary }}</p>
        <ul class="record">
          <li v-for="step in completed" :key="step.id">{{ step.label }}</li>
          <li v-for="file in current" :key="file.artifact_id">{{ t('tasks.card.publishedFile', { name: file.name }) }}</li>
          <li>{{ facts.at(-1) }}</li>
        </ul>
      </details>
      <template v-else>
        <strong>{{ t('tasks.card.section.recordedProgress') }}</strong>
        <p v-if="reportedSummary" class="facts">{{ reportedSummary }}</p>
        <ul v-if="completed.length" class="record">
          <li v-for="step in completed" :key="step.id">{{ step.label }}</li>
        </ul>
        <p v-if="facts.length" class="facts">{{ facts.join(' · ') }}</p>
        <p v-if="!reportedSummary && !completed.length && !facts.length" class="facts">{{ t('tasks.card.noExecutionRecord') }}</p>
      </template>
      <details v-if="plan">
        <summary>{{ t('tasks.card.section.plan') }}</summary>
        <TaskStepProgress :progress="plan" :submitted="submitted" in-card />
      </details>
      <slot name="activity" />
    </div>
    <div v-if="pending" class="question">
      <p>{{ pending.message || pending.title }}</p>
      <template v-if="pending.type === 'confirmation' && canRevise && task.accepts_input">
        <button type="button" :disabled="busy" @click="answer(false)">{{ t('tasks.card.confirm.no') }}</button>
        <button type="button" :disabled="busy" @click="answer(true)">{{ t('tasks.card.confirm.yes') }}</button>
      </template>
      <button v-else-if="canRevise && !task.inline" type="button" @click="emit('details')">{{ t('tasks.card.action.viewPending') }}</button>
    </div>
    <p v-else-if="presentation.state === 'blocked' && presentation.message">{{ presentation.message }}</p>
    <p v-if="card.result && !submitted">{{ card.result }}</p>
    <details v-if="card.supporting_facts?.length || card.supporting_materials?.length">
      <summary>{{ t('tasks.card.section.supporting') }}</summary>
      <ul class="record">
        <li v-for="(fact, index) in card.supporting_facts" :key="'fact-' + index">{{ fact.summary }}</li>
        <li v-for="material in card.supporting_materials" :key="material.file.id">
          <a :href="supportingFileURL(material.file.id)" :download="material.name">{{ material.name }}</a>
        </li>
      </ul>
    </details>
    <PublishedArtifacts v-if="current.length" :workspace="workspace" :task-id="task.task_id" :files="current" :can-revise="!!canRevise" @revise="emit('revise', $event)" />
    <details v-if="submitted && card.result && card.result.length > 160">
      <summary>{{ t('tasks.card.section.submissionNotes') }}</summary>
      <p>{{ card.result }}</p>
    </details>
    <p v-else-if="submitted && card.result">{{ card.result }}</p>

    <details v-if="history.length">
      <summary>{{ t('tasks.card.section.history') }}</summary>
      <div v-for="entry in history" :key="entry.edition">
        <strong>{{ t('tasks.card.edition', { edition: entry.edition }) }}</strong>
        <PublishedArtifacts :files="entry.files" :workspace="workspace" :task-id="task.task_id" :can-revise="!!canRevise" @revise="emit('revise', $event)" />
      </div>
    </details>
    <details>
      <summary>{{ t('tasks.card.section.requirements') }}</summary>
      <p>{{ card.requirements }}</p>
      <small v-if="card.required_files.length">{{ t('tasks.card.requiredFiles', { files: card.required_files.join(listSeparator()) }) }}</small>
    </details>
    <footer>
      <button v-if="card.state === 'review' && canRevise" class="accept" type="button" :disabled="busy" @click="decide('delivered')">{{ t('tasks.card.action.accept') }}</button>
      <button v-if="canRevise && task.planning_state !== 'planned' && task.planning_state !== 'canceled'" type="button" @click="emit('revise')">{{ t('tasks.card.action.revise') }}</button>
      <button v-if="canCancel" type="button" :disabled="busy" @click="decide('stopped')">{{ t('tasks.card.action.cancel') }}</button>
      <button v-if="card.related_task_id && canRevise" type="button" @click="emit('details', card.related_task_id)">{{ t('tasks.card.action.viewRelated') }}</button>
      <button v-if="canRevise" type="button" @click="emit('details')">{{ t('tasks.card.action.viewTask') }}</button>
    </footer>
    <p v-if="error" role="alert">{{ error }}</p>
  </section>
</template>

<style scoped>
.task-card {
  min-width: 0;
  background: var(--gb-bg-elevated, var(--id-bg-surface));
  border: 1px solid var(--gb-border-tertiary, var(--id-border-subtle));
  box-shadow: var(--gb-shadow-card, var(--id-shadow-sm));
  border-radius: 16px;
  padding: 16px;
  color: var(--gb-text-primary, var(--id-text-primary));
  overflow-wrap: anywhere;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
header > div {
  min-width: 0;
  flex: 1;
}
h3 {
  margin: 4px 0 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
  letter-spacing: -0.012em;
  color: var(--gb-text-primary, var(--id-text-primary));
}
small {
  color: var(--gb-text-tertiary, var(--id-text-muted));
  font-size: 12px;
}
.state {
  flex-shrink: 0;
  white-space: nowrap;
  padding: 3px 10px;
  background: var(--gb-bg-secondary, var(--id-bg-muted));
  color: var(--gb-text-secondary, var(--id-text-secondary));
  border-radius: 9999px;
  font-size: 11.5px;
  font-weight: 600;
}
.state[data-state=delivered] {
  color: var(--gb-success-text, var(--id-status-success));
  background: var(--gb-success-soft, var(--id-status-success-soft));
  border: 1px solid var(--gb-success-border, var(--id-status-success-border));
}
.state[data-state=review],
.state[data-state=working] {
  color: var(--gb-accent-text, var(--id-accent-primary));
  background: var(--gb-accent-soft, var(--id-accent-soft));
  border: 1px solid var(--gb-accent-border, var(--id-accent-border));
}
.state[data-state=blocked] {
  color: var(--gb-danger-text, var(--id-status-danger));
  background: var(--gb-danger-soft, var(--id-status-danger-soft));
  border: 1px solid var(--gb-danger-border, var(--id-status-danger-border));
}
.card-progress {
  margin: 0;
  padding: 12px 14px;
  background: var(--gb-bg-elevated, var(--id-bg-subtle));
  border: 1px solid var(--gb-border-tertiary, var(--id-border-subtle));
  border-radius: 12px;
  font-size: 13px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.card-progress details {
  margin: 0;
  padding: 0;
  background: transparent;
  border: 0;
  border-radius: 0;
}
.card-progress details + details {
  padding-top: 8px;
  border-top: 1px solid var(--gb-border-quaternary, var(--id-border-hairline));
}
.card-progress :deep(.step-progress) {
  padding: 0;
  border: 0;
}
.card-progress details[open] :deep(.step-progress) {
  padding-top: 8px;
}
.card-progress summary strong {
  color: var(--gb-text-primary, var(--id-text-primary));
  font-weight: 600;
  margin-right: 8px;
}
.record, .facts {
  margin: 6px 0 0;
  color: var(--gb-text-secondary, var(--id-text-secondary));
  font-size: 12.5px;
  line-height: 1.55;
}
.record {
  padding-inline-start: 16px;
}
.question {
  margin: 0;
  padding: 12px 14px;
  background: var(--gb-bg-elevated, var(--id-bg-subtle));
  border: 1px solid var(--gb-border-secondary, var(--id-border-subtle));
  border-radius: 12px;
}
.question p { margin: 0 0 8px; }
.question button {
  margin-right: 8px;
  padding: 5px 12px;
  border-radius: 9999px;
  background: var(--gb-bg-secondary, var(--id-bg-muted));
  border: 1px solid var(--gb-border-secondary, var(--id-border-subtle));
  color: var(--gb-text-primary, var(--id-text-primary));
  font-weight: 500;
}
.question button:hover:not(:disabled) {
  background: var(--gb-bg-elevated-hover, var(--id-bg-hover));
  border-color: var(--gb-border-primary, var(--id-accent-border));
}
.task-card > details {
  margin: 0;
  padding: 10px 14px;
  border-radius: 12px;
  background: var(--gb-bg-elevated, var(--id-bg-subtle));
  border: 1px solid var(--gb-border-tertiary, var(--id-border-subtle));
}
.task-card > p {
  margin: 0;
  padding: 10px 14px;
  border-radius: 12px;
  background: var(--gb-bg-quaternary, var(--id-bg-subtle));
  border: 1px solid var(--gb-border-quaternary, var(--id-border-hairline));
}
summary {
  list-style: none;
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--gb-text-secondary, var(--id-text-secondary));
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  user-select: none;
}
summary::-webkit-details-marker {
  display: none;
}
summary::before {
  content: '▸';
  font-size: 11px;
  color: var(--gb-text-tertiary, var(--id-text-muted));
  transition: transform 140ms ease;
  flex-shrink: 0;
}
details[open] > summary::before {
  transform: rotate(90deg);
}
summary:hover {
  color: var(--gb-text-primary, var(--id-text-primary));
}
details > p {
  margin: 8px 0 0;
  padding-inline-start: 14px;
  color: var(--gb-text-secondary, var(--id-text-secondary));
}
details > small {
  display: block;
  margin-top: 6px;
  padding-inline-start: 14px;
}
button { cursor: pointer; }
p { white-space: pre-wrap; font-size: 13px; line-height: 1.6; }
footer {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 4px;
  padding-top: 12px;
  border-top: 1px solid var(--gb-border-quaternary, var(--id-border-hairline));
}
button {
  border: 1px solid var(--gb-border-secondary, var(--id-border-subtle));
  background: var(--gb-bg-elevated, var(--id-bg-muted));
  color: var(--gb-text-primary, var(--id-text-primary));
  border-radius: 10px;
  font: inherit;
  font-size: 12.5px;
  font-weight: 500;
  padding: 6px 13px;
  transition: background-color 140ms ease, color 140ms ease, border-color 140ms ease;
}
button:hover:not(:disabled) {
  background: var(--gb-bg-elevated-hover, var(--id-bg-hover));
  border-color: var(--gb-border-primary, var(--id-accent-border));
}
button:disabled { opacity: .45; cursor: default; }
.accept {
  padding: 6px 14px;
  border-radius: 10px;
  border-color: var(--gb-bg-primary, var(--id-accent-primary));
  background: var(--gb-bg-primary, var(--id-accent-primary));
  color: var(--gb-text-on-primary, var(--id-text-inverse));
  font-weight: 600;
}
.accept:hover:not(:disabled) {
  background: var(--gb-bg-primary-hover, var(--id-accent-primary-hover));
  border-color: var(--gb-bg-primary-hover, var(--id-accent-primary-hover));
}
</style>
