<template>
  <div class="min-h-screen bg-background pb-16 pt-22 text-foreground">
    <div class="container mx-auto px-4">
      <BreadcrumbNav
        class="mb-5"
        :items="[
          { label: t('nav.home'), to: '/' },
          { label: t('orders.title'), to: '/me/orders' },
          { label: t('orderDetail.title') },
        ]"
      />

      <!-- Loading Skeleton -->
      <div v-if="loading" class="space-y-5">
        <div class="theme-float space-y-4 rounded-2xl bg-card p-5 md:p-6">
          <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div class="space-y-2">
              <div class="h-4 w-32 rounded theme-skeleton"></div>
              <div class="h-6 w-64 rounded theme-skeleton"></div>
            </div>
            <div class="h-9 w-36 rounded-lg theme-skeleton"></div>
          </div>
          <div class="grid grid-cols-2 gap-3 border-t pt-4 sm:grid-cols-4">
            <div v-for="i in 4" :key="i" class="h-14 rounded-xl theme-skeleton"></div>
          </div>
        </div>
        <div class="theme-float space-y-4 rounded-2xl bg-card p-5 md:p-6">
          <div class="h-5 w-28 rounded theme-skeleton"></div>
          <div class="h-20 rounded-xl theme-skeleton"></div>
        </div>
      </div>

      <EmptyState
        v-else-if="!order"
        icon="alert"
        :title="t('orderDetail.notFound')"
        :action-label="t('errorBoundary.retry')"
        @action="debouncedLoadOrder()"
      />

      <div v-else class="space-y-5">
        <!-- 1. 四节点可视化交付进度看板 + 一键复制单号联系客服 -->
        <OrderFulfillmentTimeline
          :order="order"
          :status-text="statusLabel(order.status)"
          :status-variant="statusVariant(order.status)"
          :total-amount-display="formatMoney(order.total_amount, order.currency)"
          :created-at-text="formatDate(order.created_at)"
          :paid-at-text="order.paid_at ? formatDate(order.paid_at) : ''"
          :pay-to="`/pay?order_no=${order.order_no}`"
          :pay-label="t('orderDetail.payNow')"
          can-cancel
          :cancel-label="t('orderDetail.cancel')"
          @cancel="cancelOrder"
        />

        <!-- 2. 置顶交付回执（已交付直接展示复制；人工处理中展示回执占位说明，消除等待迷茫） -->
        <div v-if="order.fulfillment" class="theme-float rounded-2xl bg-card p-5 md:p-6">
          <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-center gap-2.5">
              <h2 class="text-base font-bold">{{ t('orderDetail.fulfillmentTitle') }}</h2>
              <Badge :variant="order.fulfillment.status === 'delivered' ? 'success' : 'neutral'" size="xs">
                {{ fulfillmentStatusLabelText(order.fulfillment.status) }}
              </Badge>
            </div>
            <div class="flex items-center gap-2">
              <Button
                v-if="isFulfillmentTruncated(order.fulfillment)"
                size="sm"
                class="rounded-lg"
                :disabled="fulfillmentDownloading"
                @click="handleDownloadFulfillment(order.order_no)"
              >
                <Download class="h-4 w-4" :stroke-width="2" />
                {{ fulfillmentDownloading ? t('orderDetail.fulfillmentDownloading') : t('orderDetail.fulfillmentDownload') }}
              </Button>
              <Button
                v-if="order.fulfillment.status === 'delivered' && !isFulfillmentTruncated(order.fulfillment)"
                size="sm"
                class="rounded-lg"
                @click="handleCopyFulfillment(order.fulfillment)"
              >
                <Copy v-if="!fulfillmentCopied" class="h-4 w-4" :stroke-width="2" />
                <Check v-else class="h-4 w-4" :stroke-width="2" />
                {{ fulfillmentCopied ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}
              </Button>
            </div>
          </div>

          <div class="text-xs text-muted-foreground">
            {{ t('orderDetail.fulfillmentType') }}：{{ fulfillmentTypeLabelText(order.fulfillment.type) }}
          </div>

          <div v-if="isFulfillmentTruncated(order.fulfillment)" class="mt-3">
            <div class="mb-2 text-xs text-muted-foreground">{{ t('orderDetail.fulfillmentTotalLines', { count: order.fulfillment.payload_line_count }) }}</div>
            <div class="mb-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-700 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-400">
              {{ t('orderDetail.fulfillmentTruncatedHint') }}
            </div>
            <div class="max-h-64 overflow-y-auto whitespace-pre-wrap break-all rounded-xl bg-secondary/60 p-4 font-mono text-sm text-foreground">{{ order.fulfillment.payload }}</div>
          </div>
          <div
            v-else-if="fulfillmentDeliveryLines(order.fulfillment).length"
            class="mt-3 space-y-1 overflow-hidden break-all rounded-xl bg-secondary/60 p-4 font-mono text-sm text-foreground"
          >
            <div v-for="(line, index) in fulfillmentDeliveryLines(order.fulfillment)" :key="`fulfillment-${order.order_no || 'order'}-${index}`">{{ line }}</div>
          </div>
          <div
            v-else-if="order.fulfillment.payload"
            class="mt-3 overflow-hidden whitespace-pre-wrap break-all rounded-xl bg-secondary/60 p-4 font-mono text-sm text-foreground"
          >
            {{ order.fulfillment.payload }}
          </div>
          <div
            v-else
            class="mt-3 rounded-xl border border-dashed bg-secondary/35 p-4 text-xs leading-relaxed text-muted-foreground"
          >
            {{ t(receiptPlaceholderKey(order.status)) }}
          </div>

          <div v-if="order.fulfillment.status === 'delivered' && instructionBlocks(order.items).length" class="mt-4 space-y-3">
            <div
              v-for="(block, bi) in instructionBlocks(order.items)"
              :key="`order-inst-${bi}`"
              class="rounded-xl bg-secondary/60 p-4"
            >
              <div class="mb-2 flex items-center gap-2 text-sm font-semibold text-foreground">
                <Info class="h-4 w-4" :stroke-width="2" />
                {{ t('orderDetail.instructionsTitle') }}
              </div>
              <div class="prose prose-sm max-w-none break-words text-muted-foreground dark:prose-invert [&_img]:max-h-80 [&_img]:w-auto" v-html="block.html"></div>
            </div>
          </div>
        </div>

        <div
          v-else-if="!(order.children && order.children.length > 0) && ['paid', 'fulfilling'].includes(order.status)"
          class="theme-float rounded-2xl bg-card p-5 md:p-6"
        >
          <h2 class="text-base font-bold">{{ t('orderDetail.fulfillmentTitle') }}</h2>
          <p class="mt-3 rounded-xl border border-dashed bg-secondary/35 p-4 text-xs leading-relaxed text-muted-foreground">
            {{ t(receiptPlaceholderKey(order.status)) }}
          </p>
        </div>

        <!-- 3. 子订单详情（拆单场景） -->
        <div v-if="order.children && order.children.length > 0" class="theme-float rounded-2xl bg-card p-5 md:p-6">
          <h2 class="mb-4 text-base font-bold">{{ t('orderDetail.childOrdersTitle') }}</h2>
          <div class="space-y-4">
            <div v-for="child in order.children" :key="child.id" class="rounded-xl border bg-secondary/45 p-4">
              <div class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                <div>
                  <div class="font-mono text-xs font-semibold text-foreground">{{ t('orderDetail.childOrderNo') }}：{{ child.order_no }}</div>
                  <div class="mt-1 text-xs text-muted-foreground">
                    {{ t('orderDetail.childOrderAmount') }}：{{ formatMoney(child.total_amount, child.currency || order.currency) }}
                  </div>
                </div>
                <Badge :variant="statusVariant(resolvedChildStatus(child))" size="sm" class="self-start md:self-auto">
                  {{ statusLabel(resolvedChildStatus(child)) }}
                </Badge>
              </div>

              <!-- 子订单交付信息置顶于商品项之前 -->
              <div class="mt-4">
                <div class="mb-2 flex items-center justify-between">
                  <h3 class="text-xs font-semibold text-muted-foreground">{{ t('orderDetail.childFulfillmentTitle') }}</h3>
                  <Button
                    v-if="child.fulfillment?.status === 'delivered'"
                    size="sm"
                    class="h-8 rounded-lg text-xs"
                    @click="handleCopyFulfillment(child.fulfillment)"
                  >
                    <Copy v-if="!fulfillmentCopied" class="h-3.5 w-3.5" :stroke-width="2" />
                    <Check v-else class="h-3.5 w-3.5" :stroke-width="2" />
                    {{ fulfillmentCopied ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}
                  </Button>
                </div>
                <div v-if="child.fulfillment">
                  <div v-if="isFulfillmentTruncated(child.fulfillment)" class="mt-2">
                    <div class="mb-2 flex items-center justify-between">
                      <span class="text-xs text-muted-foreground">{{ t('orderDetail.fulfillmentTotalLines', { count: child.fulfillment.payload_line_count }) }}</span>
                      <Button
                        size="sm"
                        class="h-8 rounded-lg text-xs"
                        :disabled="fulfillmentDownloading"
                        @click="handleDownloadFulfillment(child.order_no || order.order_no)"
                      >
                        <Download class="h-3.5 w-3.5" :stroke-width="2" />
                        {{ fulfillmentDownloading ? t('orderDetail.fulfillmentDownloading') : t('orderDetail.fulfillmentDownload') }}
                      </Button>
                    </div>
                    <div class="mb-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-700 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-400">
                      {{ t('orderDetail.fulfillmentTruncatedHint') }}
                    </div>
                    <div class="max-h-48 overflow-y-auto whitespace-pre-wrap break-all rounded-xl bg-card p-3.5 font-mono text-sm text-foreground">{{ child.fulfillment.payload }}</div>
                  </div>
                  <div
                    v-else-if="fulfillmentDeliveryLines(child.fulfillment).length"
                    class="mt-2 space-y-1 overflow-hidden break-all rounded-xl bg-card p-3.5 font-mono text-sm text-foreground"
                  >
                    <div v-for="(line, index) in fulfillmentDeliveryLines(child.fulfillment)" :key="`child-fulfillment-${child.id}-${index}`">{{ line }}</div>
                  </div>
                  <div
                    v-else-if="child.fulfillment.payload"
                    class="mt-2 overflow-hidden whitespace-pre-wrap break-all rounded-xl bg-card p-3.5 font-mono text-sm text-foreground"
                  >
                    {{ child.fulfillment.payload }}
                  </div>
                  <div v-else class="mt-2 rounded-xl border border-dashed bg-card/60 p-3 text-xs text-muted-foreground">
                    {{ t(receiptPlaceholderKey(child.status || order.status)) }}
                  </div>

                  <div v-if="child.fulfillment.status === 'delivered' && instructionBlocks(child.items).length" class="mt-3 space-y-2.5">
                    <div
                      v-for="(block, bi) in instructionBlocks(child.items)"
                      :key="`child-inst-${child.id}-${bi}`"
                      class="rounded-xl bg-card p-3.5"
                    >
                      <div class="mb-1.5 flex items-center gap-2 text-xs font-semibold text-foreground">
                        <Info class="h-3.5 w-3.5" :stroke-width="2" />
                        {{ t('orderDetail.instructionsTitle') }}
                      </div>
                      <div class="prose prose-sm max-w-none break-words text-muted-foreground dark:prose-invert [&_img]:max-h-80 [&_img]:w-auto" v-html="block.html"></div>
                    </div>
                  </div>
                </div>
                <div v-else class="rounded-xl border border-dashed bg-card/60 p-3 text-xs text-muted-foreground">
                  {{ t(receiptPlaceholderKey(child.status || order.status)) }}
                </div>
              </div>

              <!-- 子订单商品与已提交账号信息 -->
              <div class="mt-4 border-t pt-3.5">
                <div v-if="child.items && child.items.length" class="space-y-3">
                  <div
                    v-for="(item, cidx) in child.items"
                    :key="cidx"
                    class="flex flex-col gap-3 border-b pb-3 text-sm last:border-b-0 last:pb-0 sm:flex-row sm:items-start sm:justify-between"
                  >
                    <div class="flex min-w-0 items-start gap-3">
                      <div class="h-13 w-13 shrink-0 overflow-hidden rounded-xl border bg-card">
                        <SmartImage :src="orderItemImage(item)" :alt="getLocalizedText(item.title)" img-class="h-full w-full object-cover" />
                      </div>
                      <div class="min-w-0">
                        <div class="font-semibold text-foreground">{{ getLocalizedText(item.title) }}</div>
                        <div class="mt-0.5 text-xs text-muted-foreground">
                          <template v-if="orderItemSkuText(item)">{{ orderItemSkuText(item) }} · </template>
                          × {{ item.quantity }} · {{ fulfillmentTypeLabelText(item.fulfillment_type) }}
                        </div>
                        <div
                          v-if="manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot).length"
                          class="mt-2.5 rounded-xl border bg-card p-3 text-xs"
                        >
                          <div class="mb-1.5 font-semibold text-muted-foreground">{{ t('orderDetail.manualSubmissionTitle') }}</div>
                          <div
                            v-for="row in manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot)"
                            :key="row.key"
                            class="mb-1 last:mb-0"
                          >
                            <span class="text-muted-foreground">{{ row.label }}：</span>
                            <span class="font-mono font-bold text-foreground">{{ row.value }}</span>
                          </div>
                        </div>
                      </div>
                    </div>
                    <div class="shrink-0 pl-16 text-left text-xs text-muted-foreground sm:pl-0 sm:text-right">
                      <div class="text-sm font-bold tabular-nums text-foreground">
                        {{ formatItemPaidAmount(item, order.currency) }}
                      </div>
                      <div v-if="hasItemDiscount(item)" class="mt-0.5 text-rose-600 dark:text-rose-300">
                        {{ t('orderDetail.itemDiscountTotalLabel') }} {{ formatItemDiscountTotal(item, order.currency) }}
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 4. 主订单商品与用户提交的订单信息 -->
        <div class="theme-float rounded-2xl bg-card p-5 md:p-6">
          <h2 class="mb-4 text-base font-bold">{{ t('orderDetail.itemsTitle') }}</h2>
          <div v-if="order.items && order.items.length > 0" class="space-y-4">
            <div
              v-for="(item, idx) in order.items"
              :key="idx"
              class="flex flex-col gap-3 border-b pb-4 last:border-b-0 last:pb-0 sm:flex-row sm:items-start sm:justify-between"
            >
              <div class="flex min-w-0 items-start gap-3.5">
                <div class="h-14 w-14 shrink-0 overflow-hidden rounded-xl border bg-secondary">
                  <SmartImage :src="orderItemImage(item)" :alt="getLocalizedText(item.title)" img-class="h-full w-full object-cover" />
                </div>
                <div class="min-w-0">
                  <div class="font-semibold text-foreground">{{ getLocalizedText(item.title) }}</div>
                  <div class="mt-0.5 text-xs text-muted-foreground">
                    <template v-if="orderItemSkuText(item)">{{ orderItemSkuText(item) }} · </template>
                    {{ t('orderDetail.quantityLabel') }} {{ item.quantity }} · {{ fulfillmentTypeLabelText(item.fulfillment_type) }}
                  </div>
                  <div v-if="item.tags && item.tags.length" class="mt-2 flex flex-wrap gap-1.5">
                    <Badge v-for="(tag, index) in item.tags" :key="index" variant="neutral" size="xs">{{ tag }}</Badge>
                  </div>
                  <div
                    v-if="manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot).length"
                    class="mt-3 rounded-xl border bg-secondary/50 p-3 text-xs"
                  >
                    <div class="mb-1.5 font-semibold text-muted-foreground">{{ t('orderDetail.manualSubmissionTitle') }}</div>
                    <div
                      v-for="row in manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot)"
                      :key="row.key"
                      class="mb-1 last:mb-0"
                    >
                      <span class="text-muted-foreground">{{ row.label }}：</span>
                      <span class="font-mono text-sm font-bold text-foreground">{{ row.value }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="shrink-0 pl-[4.375rem] text-left text-xs text-muted-foreground sm:pl-0 sm:text-right">
                <div class="text-base font-bold tabular-nums text-foreground">
                  {{ formatItemPaidAmount(item, order.currency) }}
                </div>
                <div class="mt-0.5 tabular-nums">
                  {{ t('orderDetail.unitPriceLabel') }} {{ formatMoney(item.original_unit_price, order.currency) }}
                </div>
                <div v-if="hasItemDiscount(item)" class="mt-0.5 font-medium text-rose-600 dark:text-rose-300">
                  {{ t('orderDetail.itemDiscountTotalLabel') }} {{ formatItemDiscountTotal(item, order.currency) }}
                </div>
              </div>
            </div>
          </div>
          <div v-else class="text-sm text-muted-foreground">{{ t('orderDetail.noItems') }}</div>
        </div>

        <!-- 5. 退款记录（存在退款时始终显式展示） -->
        <div v-if="showRefundRecordsCard" class="theme-float rounded-2xl bg-card p-5 md:p-6">
          <h2 class="mb-4 text-base font-bold">{{ t('orderDetail.refundRecordsTitle') }}</h2>
          <div v-if="refundRecords.length > 0" class="overflow-x-auto rounded-xl border">
            <Table>
              <TableHeader>
                <TableRow class="bg-muted/50">
                  <TableHead class="px-4">{{ t('orderDetail.refundRecordTime') }}</TableHead>
                  <TableHead class="px-4">{{ t('orderDetail.refundRecordAmount') }}</TableHead>
                  <TableHead class="px-4">{{ t('orderDetail.refundRecordReason') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="(record, idx) in refundRecords" :key="`refund-record-row-${idx}`">
                  <TableCell class="whitespace-nowrap px-4 text-xs text-muted-foreground">{{ formatDate(record.created_at) }}</TableCell>
                  <TableCell class="whitespace-nowrap px-4 text-sm tabular-nums text-foreground">{{ formatMoney(record.amount, record.currency || order.currency) }}</TableCell>
                  <TableCell class="whitespace-pre-wrap break-words px-4 text-xs text-muted-foreground">{{ refundReasonText(record.remark) }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
          <div v-else class="text-sm text-muted-foreground">{{ t('orderDetail.refundRecordsEmpty') }}</div>
        </div>

        <!-- 6. 账单金额与时间明细（折叠收纳，避免干扰首屏交付进度与回执） -->
        <details class="theme-float group rounded-2xl bg-card">
          <summary class="flex cursor-pointer list-none items-center justify-between px-5 py-4 text-sm font-semibold text-foreground select-none md:px-6">
            <span>{{ t('storefront.timeline.billingDetailsToggle') }}</span>
            <ChevronDown class="h-4 w-4 text-muted-foreground transition-transform group-open:rotate-180" aria-hidden="true" />
          </summary>
          <div class="space-y-5 border-t px-5 pb-5 pt-4 md:px-6 md:pb-6">
            <div>
              <h3 class="mb-3 text-xs font-semibold text-muted-foreground">{{ t('orderDetail.amountTitle') }}</h3>
              <div class="grid grid-cols-1 gap-3 text-sm sm:grid-cols-3">
                <div class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountOriginal') }}</div>
                  <div class="mt-1 font-semibold tabular-nums text-foreground">{{ formatMoney(order.original_amount, order.currency) }}</div>
                </div>
                <div class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountDiscount') }}</div>
                  <div
                    class="mt-1 font-semibold tabular-nums"
                    :class="hasDiscountAmount(order.discount_amount) ? 'text-rose-600 dark:text-rose-300' : 'text-foreground'"
                  >
                    {{ formatDiscountMoney(order.discount_amount, order.currency) }}
                  </div>
                </div>
                <div class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountTotal') }}</div>
                  <div class="mt-1 font-bold tabular-nums text-foreground">{{ formatMoney(order.total_amount, order.currency) }}</div>
                </div>
                <div v-if="hasAmount(order.wallet_paid_amount)" class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountWalletPaid') }}</div>
                  <div class="mt-1 font-semibold tabular-nums text-foreground">{{ formatMoney(order.wallet_paid_amount, order.currency) }}</div>
                </div>
                <div v-if="hasAmount(order.online_paid_amount)" class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountOnlinePaid') }}</div>
                  <div class="mt-1 font-semibold tabular-nums text-foreground">{{ formatMoney(order.online_paid_amount, order.currency) }}</div>
                </div>
                <div v-if="hasAmount(order.refunded_amount)" class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountRefunded') }}</div>
                  <div class="mt-1 font-semibold tabular-nums text-foreground">{{ formatMoney(order.refunded_amount, order.currency) }}</div>
                </div>
                <div v-if="hasDiscountAmount(order.member_discount_amount)" class="rounded-xl border border-amber-200 bg-amber-50/50 p-3.5 dark:border-amber-800 dark:bg-amber-950/30">
                  <div class="text-xs text-amber-700 dark:text-amber-400">{{ t('orderDetail.amountMemberDiscount') }}</div>
                  <div class="mt-1 font-semibold tabular-nums text-amber-700 dark:text-amber-400">{{ formatDiscountMoney(order.member_discount_amount, order.currency) }}</div>
                </div>
                <div v-if="hasDiscountAmount(order.wholesale_discount_amount)" class="rounded-xl border border-emerald-200 bg-emerald-50/50 p-3.5 dark:border-emerald-800 dark:bg-emerald-950/30">
                  <div class="text-xs text-emerald-700 dark:text-emerald-400">{{ t('orderDetail.amountWholesaleDiscount') }}</div>
                  <div class="mt-1 font-semibold tabular-nums text-emerald-700 dark:text-emerald-400">{{ formatDiscountMoney(order.wholesale_discount_amount, order.currency) }}</div>
                </div>
              </div>
            </div>

            <div v-if="showTimeCard">
              <h3 class="mb-3 text-xs font-semibold text-muted-foreground">{{ t('orderDetail.timeTitle') }}</h3>
              <div class="grid grid-cols-1 gap-3 text-sm sm:grid-cols-3">
                <div class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.createdAtLabel') }}</div>
                  <div class="mt-1 text-foreground">{{ formatDate(order.created_at) }}</div>
                </div>
                <div v-if="order.paid_at" class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.paidAtLabel') }}</div>
                  <div class="mt-1 text-foreground">{{ formatDate(order.paid_at) }}</div>
                </div>
                <div v-if="order.expires_at" class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.expiresAtLabel') }}</div>
                  <div class="mt-1 text-foreground">{{ formatDate(order.expires_at) }}</div>
                </div>
                <div v-if="order.canceled_at" class="rounded-xl bg-secondary/60 p-3.5">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.canceledAtLabel') }}</div>
                  <div class="mt-1 text-foreground">{{ formatDate(order.canceled_at) }}</div>
                </div>
              </div>
            </div>
          </div>
        </details>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ChevronDown, Copy, Check, Download, Info } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import EmptyState from '../components/EmptyState.vue'
import BreadcrumbNav from '../components/BreadcrumbNav.vue'
import SmartImage from '../components/SmartImage.vue'
import OrderFulfillmentTimeline from '../components/order/OrderFulfillmentTimeline.vue'
import { receiptPlaceholderKey } from '../utils/orderProgress'
import { useOrderDetail } from '../composables/useOrderDetail'

const { t } = useI18n()

const {
  loading, order, debouncedLoadOrder, cancelOrder,
  statusLabel, statusVariant, fulfillmentTypeLabelText, fulfillmentStatusLabelText,
  formatDate, getLocalizedText, formatMoney, formatDiscountMoney, hasDiscountAmount, hasAmount,
  refundReasonText, showRefundRecordsCard, refundRecords, showTimeCard,
  orderItemImage, orderItemSkuText, manualSubmissionRows,
  hasItemDiscount, formatItemDiscountTotal, formatItemPaidAmount, resolvedChildStatus,
  fulfillmentDeliveryLines, instructionBlocks, isFulfillmentTruncated,
  fulfillmentCopied, handleCopyFulfillment, fulfillmentDownloading, handleDownloadFulfillment,
} = useOrderDetail()
</script>
