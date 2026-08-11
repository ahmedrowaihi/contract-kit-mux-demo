package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/assets */
public suspend fun AssetsApi.listAssets(
    limit: Int?,
    page: Int?,
    cursor: String?,
    liveStreamId: String?,
    uploadId: String?
): ListAssetsResponse {
    return this.listAssets(limit = limit, page = page, cursor = cursor, liveStreamId = liveStreamId, uploadId = uploadId, options = RequestOptions())
}

/** GET /video/v1/assets */
public suspend fun AssetsApi.listAssetsWithResponse(
    limit: Int?,
    page: Int?,
    cursor: String?,
    liveStreamId: String?,
    uploadId: String?
): Pair<ListAssetsResponse, Response> {
    return this.listAssetsWithResponse(limit = limit, page = page, cursor = cursor, liveStreamId = liveStreamId, uploadId = uploadId, options = RequestOptions())
}

/** POST /video/v1/assets */
public suspend fun AssetsApi.createAsset(
    body: CreateAssetRequest
): AssetResponse {
    return this.createAsset(body = body, options = RequestOptions())
}

/** POST /video/v1/assets */
public suspend fun AssetsApi.createAssetWithResponse(
    body: CreateAssetRequest
): Pair<AssetResponse, Response> {
    return this.createAssetWithResponse(body = body, options = RequestOptions())
}

/** GET /video/v1/assets/{ASSET_ID} */
public suspend fun AssetsApi.getAsset(
    ASSETID: String
): AssetResponse {
    return this.getAsset(ASSETID = ASSETID, options = RequestOptions())
}

/** GET /video/v1/assets/{ASSET_ID} */
public suspend fun AssetsApi.getAssetWithResponse(
    ASSETID: String
): Pair<AssetResponse, Response> {
    return this.getAssetWithResponse(ASSETID = ASSETID, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID} */
public suspend fun AssetsApi.deleteAsset(
    ASSETID: String
) {
    this.deleteAsset(ASSETID = ASSETID, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID} */
public suspend fun AssetsApi.deleteAssetWithResponse(
    ASSETID: String
): Response {
    return this.deleteAssetWithResponse(ASSETID = ASSETID, options = RequestOptions())
}

/** PATCH /video/v1/assets/{ASSET_ID} */
public suspend fun AssetsApi.updateAsset(
    ASSETID: String,
    body: UpdateAssetRequest
): AssetResponse {
    return this.updateAsset(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** PATCH /video/v1/assets/{ASSET_ID} */
public suspend fun AssetsApi.updateAssetWithResponse(
    ASSETID: String,
    body: UpdateAssetRequest
): Pair<AssetResponse, Response> {
    return this.updateAssetWithResponse(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** GET /video/v1/assets/{ASSET_ID}/input-info */
public suspend fun AssetsApi.getAssetInputInfo(
    ASSETID: String
): GetAssetInputInfoResponse {
    return this.getAssetInputInfo(ASSETID = ASSETID, options = RequestOptions())
}

/** GET /video/v1/assets/{ASSET_ID}/input-info */
public suspend fun AssetsApi.getAssetInputInfoWithResponse(
    ASSETID: String
): Pair<GetAssetInputInfoResponse, Response> {
    return this.getAssetInputInfoWithResponse(ASSETID = ASSETID, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/playback-ids */
public suspend fun AssetsApi.createAssetPlaybackId(
    ASSETID: String,
    body: CreatePlaybackIDRequest
): CreatePlaybackIDResponse {
    return this.createAssetPlaybackId(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/playback-ids */
public suspend fun AssetsApi.createAssetPlaybackIdWithResponse(
    ASSETID: String,
    body: CreatePlaybackIDRequest
): Pair<CreatePlaybackIDResponse, Response> {
    return this.createAssetPlaybackIdWithResponse(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
public suspend fun AssetsApi.getAssetPlaybackId(
    ASSETID: String,
    PLAYBACKID: String
): GetAssetPlaybackIDResponse {
    return this.getAssetPlaybackId(ASSETID = ASSETID, PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
public suspend fun AssetsApi.getAssetPlaybackIdWithResponse(
    ASSETID: String,
    PLAYBACKID: String
): Pair<GetAssetPlaybackIDResponse, Response> {
    return this.getAssetPlaybackIdWithResponse(ASSETID = ASSETID, PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
public suspend fun AssetsApi.deleteAssetPlaybackId(
    ASSETID: String,
    PLAYBACKID: String
) {
    this.deleteAssetPlaybackId(ASSETID = ASSETID, PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
public suspend fun AssetsApi.deleteAssetPlaybackIdWithResponse(
    ASSETID: String,
    PLAYBACKID: String
): Response {
    return this.deleteAssetPlaybackIdWithResponse(ASSETID = ASSETID, PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** PUT /video/v1/assets/{ASSET_ID}/mp4-support */
public suspend fun AssetsApi.updateAssetMp4Support(
    ASSETID: String,
    body: UpdateAssetMP4SupportRequest
): AssetResponse {
    return this.updateAssetMp4Support(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** PUT /video/v1/assets/{ASSET_ID}/mp4-support */
public suspend fun AssetsApi.updateAssetMp4SupportWithResponse(
    ASSETID: String,
    body: UpdateAssetMP4SupportRequest
): Pair<AssetResponse, Response> {
    return this.updateAssetMp4SupportWithResponse(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** PUT /video/v1/assets/{ASSET_ID}/master-access */
public suspend fun AssetsApi.updateAssetMasterAccess(
    ASSETID: String,
    body: UpdateAssetMasterAccessRequest
): AssetResponse {
    return this.updateAssetMasterAccess(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** PUT /video/v1/assets/{ASSET_ID}/master-access */
public suspend fun AssetsApi.updateAssetMasterAccessWithResponse(
    ASSETID: String,
    body: UpdateAssetMasterAccessRequest
): Pair<AssetResponse, Response> {
    return this.updateAssetMasterAccessWithResponse(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/static-renditions */
public suspend fun AssetsApi.createAssetStaticRendition(
    ASSETID: String,
    body: CreateStaticRenditionRequest
): CreateStaticRenditionResponse {
    return this.createAssetStaticRendition(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/static-renditions */
public suspend fun AssetsApi.createAssetStaticRenditionWithResponse(
    ASSETID: String,
    body: CreateStaticRenditionRequest
): Pair<CreateStaticRenditionResponse, Response> {
    return this.createAssetStaticRenditionWithResponse(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID} */
public suspend fun AssetsApi.deleteAssetStaticRendition(
    ASSETID: String,
    STATICRENDITIONID: String
) {
    this.deleteAssetStaticRendition(ASSETID = ASSETID, STATICRENDITIONID = STATICRENDITIONID, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID} */
public suspend fun AssetsApi.deleteAssetStaticRenditionWithResponse(
    ASSETID: String,
    STATICRENDITIONID: String
): Response {
    return this.deleteAssetStaticRenditionWithResponse(ASSETID = ASSETID, STATICRENDITIONID = STATICRENDITIONID, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/tracks */
public suspend fun AssetsApi.createAssetTrack(
    ASSETID: String,
    body: CreateTrackRequest
): CreateTrackResponse {
    return this.createAssetTrack(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/tracks */
public suspend fun AssetsApi.createAssetTrackWithResponse(
    ASSETID: String,
    body: CreateTrackRequest
): Pair<CreateTrackResponse, Response> {
    return this.createAssetTrackWithResponse(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
public suspend fun AssetsApi.deleteAssetTrack(
    ASSETID: String,
    TRACKID: String
) {
    this.deleteAssetTrack(ASSETID = ASSETID, TRACKID = TRACKID, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
public suspend fun AssetsApi.deleteAssetTrackWithResponse(
    ASSETID: String,
    TRACKID: String
): Response {
    return this.deleteAssetTrackWithResponse(ASSETID = ASSETID, TRACKID = TRACKID, options = RequestOptions())
}

/** PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
public suspend fun AssetsApi.updateAssetTrack(
    ASSETID: String,
    TRACKID: String,
    body: UpdateAssetTrackRequest
): UpdateAssetTrackResponse {
    return this.updateAssetTrack(ASSETID = ASSETID, TRACKID = TRACKID, body = body, options = RequestOptions())
}

/** PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
public suspend fun AssetsApi.updateAssetTrackWithResponse(
    ASSETID: String,
    TRACKID: String,
    body: UpdateAssetTrackRequest
): Pair<UpdateAssetTrackResponse, Response> {
    return this.updateAssetTrackWithResponse(ASSETID = ASSETID, TRACKID = TRACKID, body = body, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles */
public suspend fun AssetsApi.generateAssetTrackSubtitles(
    ASSETID: String,
    TRACKID: String,
    body: GenerateTrackSubtitlesRequest
): GenerateTrackSubtitlesResponse {
    return this.generateAssetTrackSubtitles(ASSETID = ASSETID, TRACKID = TRACKID, body = body, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles */
public suspend fun AssetsApi.generateAssetTrackSubtitlesWithResponse(
    ASSETID: String,
    TRACKID: String,
    body: GenerateTrackSubtitlesRequest
): Pair<GenerateTrackSubtitlesResponse, Response> {
    return this.generateAssetTrackSubtitlesWithResponse(ASSETID = ASSETID, TRACKID = TRACKID, body = body, options = RequestOptions())
}

/** GET /video/v1/assets/{ASSET_ID}/shots */
public suspend fun AssetsApi.getAssetShots(
    ASSETID: String
): GetAssetShotsResponse {
    return this.getAssetShots(ASSETID = ASSETID, options = RequestOptions())
}

/** GET /video/v1/assets/{ASSET_ID}/shots */
public suspend fun AssetsApi.getAssetShotsWithResponse(
    ASSETID: String
): Pair<GetAssetShotsResponse, Response> {
    return this.getAssetShotsWithResponse(ASSETID = ASSETID, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/shots */
public suspend fun AssetsApi.generateAssetShots(
    ASSETID: String,
    body: GenerateAssetShotsRequest
): GenerateAssetShotsResponse {
    return this.generateAssetShots(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** POST /video/v1/assets/{ASSET_ID}/shots */
public suspend fun AssetsApi.generateAssetShotsWithResponse(
    ASSETID: String,
    body: GenerateAssetShotsRequest
): Pair<GenerateAssetShotsResponse, Response> {
    return this.generateAssetShotsWithResponse(ASSETID = ASSETID, body = body, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID}/shots */
public suspend fun AssetsApi.deleteAssetShots(
    ASSETID: String
) {
    this.deleteAssetShots(ASSETID = ASSETID, options = RequestOptions())
}

/** DELETE /video/v1/assets/{ASSET_ID}/shots */
public suspend fun AssetsApi.deleteAssetShotsWithResponse(
    ASSETID: String
): Response {
    return this.deleteAssetShotsWithResponse(ASSETID = ASSETID, options = RequestOptions())
}
