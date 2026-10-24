# Clerk認証

このアプリの認証はClerkに統一しています。

- Next.jsは`ClerkProvider`、`proxy.ts`、`/signin`、`/signup`を使用します。
- ブラウザからバックエンドへClerkセッションJWTを`Authorization: Bearer`で送信します。
- Go APIはClerk JWTを検証し、Clerkのsubjectをアプリ内ユーザーIDとして初回アクセス時にユーザーを作成・同期します。
- Clerkのメール、表示名、ユーザー名、プロフィール画像をEvent Managerの`users`へ同期します。
- `bio`、`connpass_id`、イベント所有権などEvent Manager固有の情報はアプリDBで保持します。
- `CLERK_SECRET_KEY`はバックエンド専用です。ブラウザやログへ出力しません。

## ユーザー情報の正本

Clerkを共通ユーザー情報の正本とします。Clerkの`user_id`は`users.id`に保存し、共通利用できるメール、表示名、ユーザー名、プロフィール画像はClerkから同期します。

Event Manager固有の`bio`、`connpass_id`、イベントとの関係はアプリDBの責任範囲です。Clerk側で未設定のプロフィール項目は、既存のDB値をログイン同期で消去しません。

## 必要な設定

バックエンドには`CLERK_SECRET_KEY`、必要に応じて`CLERK_JWT_AUDIENCE`と`CLERK_AUTHORIZED_PARTIES`を設定します。フロントエンドには`NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY`を設定します。

ユーザー、イベント、認証設定は新しいClerkアプリを基準に作成してください。旧認証プロバイダーやユーザー一括取り込みはサポートしません。
