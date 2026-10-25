import { notFound, redirect } from 'next/navigation';
import { canonicalBotSlug, DEFAULT_BOT_SYMBOL } from '@/lib/tradingBots';

/** Giữ tương thích link cũ /trading-bots/<type> → redirect về slug + mã mặc định. */
export default async function BotTypeIndex({ params }: { params: Promise<{ type: string }> }) {
  const { type } = await params;
  const slug = canonicalBotSlug(type);
  if (!slug) notFound();
  redirect(`/trading-bots/${slug}/${DEFAULT_BOT_SYMBOL}`);
}
