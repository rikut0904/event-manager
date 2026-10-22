# Clerk認証

このアプリの認証はClerkに統一しています。

- Next.jsは`ClerkProvider`、`proxy.ts`、`/signin`、`/signup`を使用します。
- ブラウザからバックエンドへClerkセッションJWTを`Authorization: Bearer`で送信します。
- Go APIはClerk JWTを検証し、Clerkのsubjectをアプリ内ユーザーIDとして初回アクセス時にユーザーを作成します。
- `CLERK_SECRET_KEY`はバックエンド専用です。ブラウザやログへ出力しません。

## 必要な設定

バックエンドには`CLERK_SECRET_KEY`、必要に応じて`CLERK_JWT_AUDIENCE`と`CLERK_AUTHORIZED_PARTIES`を設定します。フロントエンドには`NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY`を設定します。

ユーザー、イベント、認証設定は新しいClerkアプリを基準に作成してください。旧認証プロバイダーやユーザー一括取り込みはサポートしません。
