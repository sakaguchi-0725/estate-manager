<script setup lang="ts">
import { ref } from 'vue'
import { MailCheckIcon } from '@lucide/vue'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/shared/ui/card'
import { Input } from '@/shared/ui/input'
import { Label } from '@/shared/ui/label'
import { NativeSelect, NativeSelectOption } from '@/shared/ui/native-select'
import { Separator } from '@/shared/ui/separator'

const licensors = ref([
  '国土交通大臣',
  ...[
    '北海道',
    '青森県',
    '岩手県',
    '宮城県',
    '秋田県',
    '山形県',
    '福島県',
    '茨城県',
    '栃木県',
    '群馬県',
    '埼玉県',
    '千葉県',
    '東京都',
    '神奈川県',
    '新潟県',
    '富山県',
    '石川県',
    '福井県',
    '山梨県',
    '長野県',
    '岐阜県',
    '静岡県',
    '愛知県',
    '三重県',
    '滋賀県',
    '京都府',
    '大阪府',
    '兵庫県',
    '奈良県',
    '和歌山県',
    '鳥取県',
    '島根県',
    '岡山県',
    '広島県',
    '山口県',
    '徳島県',
    '香川県',
    '愛媛県',
    '高知県',
    '福岡県',
    '佐賀県',
    '長崎県',
    '熊本県',
    '大分県',
    '宮崎県',
    '鹿児島県',
    '沖縄県',
  ].map((p) => `${p}知事`),
])

const form = ref({
  storeName: '',
  address: '',
  licensor: '大阪府知事',
  renewalCount: '',
  licenseNumber: '',
  lastName: '',
  firstName: '',
  email: '',
})
const submitted = ref(false)
</script>

<template>
  <Card v-if="submitted" class="mx-auto max-w-lg">
    <CardContent class="flex flex-col items-center gap-3 py-8 text-center">
      <MailCheckIcon class="size-10 text-green-600" />
      <h1 class="text-lg font-bold">申請を受け付けました</h1>
      <p class="text-sm text-muted-foreground">審査結果はメールでお知らせします。</p>
    </CardContent>
  </Card>

  <Card v-else class="mx-auto max-w-lg">
    <CardHeader>
      <CardTitle>利用申請</CardTitle>
    </CardHeader>
    <CardContent>
      <form class="space-y-5" @submit.prevent="submitted = true">
        <h2 class="font-semibold">店舗</h2>
        <div class="space-y-2">
          <Label for="store-name">店舗名</Label>
          <Input
            id="store-name"
            v-model="form.storeName"
            required
            placeholder="みどり不動産 十三店"
          />
        </div>
        <div class="space-y-2">
          <Label for="store-address">住所</Label>
          <Input id="store-address" v-model="form.address" required />
        </div>
        <div class="space-y-2">
          <Label>宅建業の免許番号</Label>
          <div class="flex flex-wrap items-center gap-2 text-sm">
            <NativeSelect v-model="form.licensor">
              <NativeSelectOption v-for="licensor in licensors" :key="licensor" :value="licensor">
                {{ licensor }}
              </NativeSelectOption>
            </NativeSelect>
            (
            <Input
              v-model="form.renewalCount"
              inputmode="numeric"
              required
              class="w-12 text-center"
              aria-label="更新回数"
            />
            ) 第
            <Input
              v-model="form.licenseNumber"
              inputmode="numeric"
              required
              class="w-28"
              aria-label="番号"
            />
            号
          </div>
        </div>

        <Separator />

        <h2 class="font-semibold">管理責任者</h2>
        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-2">
            <Label for="manager-last-name">姓</Label>
            <Input id="manager-last-name" v-model="form.lastName" required />
          </div>
          <div class="space-y-2">
            <Label for="manager-first-name">名</Label>
            <Input id="manager-first-name" v-model="form.firstName" required />
          </div>
        </div>
        <div class="space-y-2">
          <Label for="manager-email">メールアドレス</Label>
          <Input id="manager-email" v-model="form.email" type="email" required />
        </div>

        <Button type="submit" class="w-full">申請する</Button>
      </form>
    </CardContent>
  </Card>
</template>
