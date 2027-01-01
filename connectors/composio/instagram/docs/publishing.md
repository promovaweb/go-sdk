# Publicação de conteúdo

A publicação no Instagram via Meta Graph API acontece em etapas: primeiro você
cria um container de mídia, aguarda o processamento atingir o estado `FINISHED`
e só então publica o container.

O pacote oferece três ajudantes multi-etapa que cuidam desse fluxo com
segurança (`PublishPhoto`, `PublishVideo` e `PublishCarousel`), além das ações
individuais (`CreateMedia`, `CreateCarousel`, `GetPostStatus`, `PublishMedia`).

> **URLs públicas obrigatórias:** `ImageURL`, `VideoURL` e `CoverURL` precisam
> apontar para arquivos acessíveis via HTTP/HTTPS público para que os servidores
> da Meta consigam baixar a mídia.

## Publicar foto (`PublishPhoto`)

`PublishPhoto` executa:

1. `CreateMedia` (`INSTAGRAM_POST_IG_USER_MEDIA`) com `image_url`, `caption` e `alt_text` opcional.
2. Polling em `GetPostStatus` (`INSTAGRAM_GET_POST_STATUS`) até `FINISHED`.
3. `PublishMedia` (`INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH`) com o `creation_id`.

```go
res, err := ig.PublishPhoto(ctx, instagram.PublishPhotoRequest{
	IGUserID: "17841400000000001",
	ImageURL: "https://cdn.example.com/foto.jpg",
	Caption:  "Foto publicada via Go",
	AltText:  "Descrição acessível da imagem",
})
if err != nil {
	// res.ContainerID preserva o container já criado se a etapa falhar.
	return err
}
fmt.Println(res.MediaID)
```

## Publicar vídeo ou Reel (`PublishVideo`)

`PublishVideo` usa `MediaType: "REELS"` por padrão quando `MediaType` vem vazio.
Para publicar um Story em vídeo, informe `MediaType: "STORIES"`.

```go
res, err := ig.PublishVideo(ctx, instagram.PublishVideoRequest{
	IGUserID:  "17841400000000001",
	VideoURL:  "https://cdn.example.com/reel.mp4",
	MediaType: "REELS",
	Caption:   "Reel publicado via Go",
	CoverURL:  "https://cdn.example.com/capa.jpg",
})
if err != nil {
	return err
}
fmt.Println(res.MediaID)
```

## Publicar Story de imagem

Para publicar um Story de imagem, use os passos individuais com `MediaType: "STORIES"`:

1. `ig.CreateMedia(ctx, instagram.CreateMediaParams{IGUserID: id, ImageURL: url, MediaType: "STORIES"})`
2. Aguarde `ig.GetPostStatus(ctx, instagram.GetPostStatusParams{CreationID: containerID})` retornar `FINISHED`.
3. `ig.PublishMedia(ctx, instagram.PublishMediaParams{IGUserID: id, CreationID: containerID})`

## Publicar carrossel (`PublishCarousel`)

`PublishCarousel` aceita de **2 a 20 itens** (fotos e/ou vídeos):

1. Cria cada item filho com `IsCarouselItem: true` e aguarda `FINISHED`.
2. Cria o container pai com `CreateCarousel` (`INSTAGRAM_CREATE_CAROUSEL_CONTAINER`) e aguarda `FINISHED`.
3. Publica o container pai com `PublishMedia`.

```go
res, err := ig.PublishCarousel(ctx, instagram.PublishCarouselRequest{
	IGUserID: "17841400000000001",
	Caption:  "Carrossel com foto e vídeo",
	Items: []instagram.CarouselItem{
		{ImageURL: "https://cdn.example.com/slide-1.jpg", AltText: "Slide 1"},
		{VideoURL: "https://cdn.example.com/slide-2.mp4"},
	},
})
if err != nil {
	// res.ChildContainerIDs e res.CarouselContainerID preservam o progresso parcial.
	return err
}
fmt.Println(res.MediaID)
```

## Proteção contra post duplicado

- Nenhuma ação de escrita ou publicação é repetida automaticamente em erro de rede.
- Nenhum ajudante chama `PublishMedia` se o container não atingir `FINISHED` (caso contrário retorna `ErrMediaNotReady`).
- Se `PublishMedia` responder sucesso sem `media_id`, o ajudante retorna `ErrPublishResultUncertain` com `ContainerID` e `PublishLogID`.
- Se a rede cair ao ler a resposta da publicação, o cliente base retorna `composio.ErrWriteResponseUnreadable`.
- Em ambos os casos (`ErrPublishResultUncertain` ou `composio.ErrWriteResponseUnreadable`), **consulte a conta antes de tentar novamente** para evitar post duplicado.

## Conferir cota de publicação

Antes de publicar em lote, consulte o limite diário da conta com `GetPublishingLimit`:

```go
limit, _, err := ig.GetPublishingLimit(ctx, instagram.GetPublishingLimitParams{
	IGUserID: "17841400000000001",
})
```
