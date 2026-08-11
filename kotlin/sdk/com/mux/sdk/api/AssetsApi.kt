package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface AssetsApi {
    /** GET /video/v1/assets */
    suspend fun listAssets(
        limit: Int?,
        page: Int?,
        cursor: String?,
        liveStreamId: String?,
        uploadId: String?,
        options: RequestOptions
    ): ListAssetsResponse

    /** GET /video/v1/assets */
    suspend fun listAssetsWithResponse(
        limit: Int?,
        page: Int?,
        cursor: String?,
        liveStreamId: String?,
        uploadId: String?,
        options: RequestOptions
    ): Pair<ListAssetsResponse, Response>

    /** POST /video/v1/assets */
    suspend fun createAsset(
        body: CreateAssetRequest,
        options: RequestOptions
    ): AssetResponse

    /** POST /video/v1/assets */
    suspend fun createAssetWithResponse(
        body: CreateAssetRequest,
        options: RequestOptions
    ): Pair<AssetResponse, Response>

    /** GET /video/v1/assets/{ASSET_ID} */
    suspend fun getAsset(
        ASSETID: String,
        options: RequestOptions
    ): AssetResponse

    /** GET /video/v1/assets/{ASSET_ID} */
    suspend fun getAssetWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Pair<AssetResponse, Response>

    /** DELETE /video/v1/assets/{ASSET_ID} */
    suspend fun deleteAsset(
        ASSETID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/assets/{ASSET_ID} */
    suspend fun deleteAssetWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Response

    /** PATCH /video/v1/assets/{ASSET_ID} */
    suspend fun updateAsset(
        ASSETID: String,
        body: UpdateAssetRequest,
        options: RequestOptions
    ): AssetResponse

    /** PATCH /video/v1/assets/{ASSET_ID} */
    suspend fun updateAssetWithResponse(
        ASSETID: String,
        body: UpdateAssetRequest,
        options: RequestOptions
    ): Pair<AssetResponse, Response>

    /** GET /video/v1/assets/{ASSET_ID}/input-info */
    suspend fun getAssetInputInfo(
        ASSETID: String,
        options: RequestOptions
    ): GetAssetInputInfoResponse

    /** GET /video/v1/assets/{ASSET_ID}/input-info */
    suspend fun getAssetInputInfoWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Pair<GetAssetInputInfoResponse, Response>

    /** POST /video/v1/assets/{ASSET_ID}/playback-ids */
    suspend fun createAssetPlaybackId(
        ASSETID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ): CreatePlaybackIDResponse

    /** POST /video/v1/assets/{ASSET_ID}/playback-ids */
    suspend fun createAssetPlaybackIdWithResponse(
        ASSETID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ): Pair<CreatePlaybackIDResponse, Response>

    /** GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
    suspend fun getAssetPlaybackId(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): GetAssetPlaybackIDResponse

    /** GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
    suspend fun getAssetPlaybackIdWithResponse(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): Pair<GetAssetPlaybackIDResponse, Response>

    /** DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
    suspend fun deleteAssetPlaybackId(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
    suspend fun deleteAssetPlaybackIdWithResponse(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): Response

    /** PUT /video/v1/assets/{ASSET_ID}/mp4-support */
    suspend fun updateAssetMp4Support(
        ASSETID: String,
        body: UpdateAssetMP4SupportRequest,
        options: RequestOptions
    ): AssetResponse

    /** PUT /video/v1/assets/{ASSET_ID}/mp4-support */
    suspend fun updateAssetMp4SupportWithResponse(
        ASSETID: String,
        body: UpdateAssetMP4SupportRequest,
        options: RequestOptions
    ): Pair<AssetResponse, Response>

    /** PUT /video/v1/assets/{ASSET_ID}/master-access */
    suspend fun updateAssetMasterAccess(
        ASSETID: String,
        body: UpdateAssetMasterAccessRequest,
        options: RequestOptions
    ): AssetResponse

    /** PUT /video/v1/assets/{ASSET_ID}/master-access */
    suspend fun updateAssetMasterAccessWithResponse(
        ASSETID: String,
        body: UpdateAssetMasterAccessRequest,
        options: RequestOptions
    ): Pair<AssetResponse, Response>

    /** POST /video/v1/assets/{ASSET_ID}/static-renditions */
    suspend fun createAssetStaticRendition(
        ASSETID: String,
        body: CreateStaticRenditionRequest,
        options: RequestOptions
    ): CreateStaticRenditionResponse

    /** POST /video/v1/assets/{ASSET_ID}/static-renditions */
    suspend fun createAssetStaticRenditionWithResponse(
        ASSETID: String,
        body: CreateStaticRenditionRequest,
        options: RequestOptions
    ): Pair<CreateStaticRenditionResponse, Response>

    /** DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID} */
    suspend fun deleteAssetStaticRendition(
        ASSETID: String,
        STATICRENDITIONID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID} */
    suspend fun deleteAssetStaticRenditionWithResponse(
        ASSETID: String,
        STATICRENDITIONID: String,
        options: RequestOptions
    ): Response

    /** POST /video/v1/assets/{ASSET_ID}/tracks */
    suspend fun createAssetTrack(
        ASSETID: String,
        body: CreateTrackRequest,
        options: RequestOptions
    ): CreateTrackResponse

    /** POST /video/v1/assets/{ASSET_ID}/tracks */
    suspend fun createAssetTrackWithResponse(
        ASSETID: String,
        body: CreateTrackRequest,
        options: RequestOptions
    ): Pair<CreateTrackResponse, Response>

    /** DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
    suspend fun deleteAssetTrack(
        ASSETID: String,
        TRACKID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
    suspend fun deleteAssetTrackWithResponse(
        ASSETID: String,
        TRACKID: String,
        options: RequestOptions
    ): Response

    /** PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
    suspend fun updateAssetTrack(
        ASSETID: String,
        TRACKID: String,
        body: UpdateAssetTrackRequest,
        options: RequestOptions
    ): UpdateAssetTrackResponse

    /** PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
    suspend fun updateAssetTrackWithResponse(
        ASSETID: String,
        TRACKID: String,
        body: UpdateAssetTrackRequest,
        options: RequestOptions
    ): Pair<UpdateAssetTrackResponse, Response>

    /** POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles */
    suspend fun generateAssetTrackSubtitles(
        ASSETID: String,
        TRACKID: String,
        body: GenerateTrackSubtitlesRequest,
        options: RequestOptions
    ): GenerateTrackSubtitlesResponse

    /** POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles */
    suspend fun generateAssetTrackSubtitlesWithResponse(
        ASSETID: String,
        TRACKID: String,
        body: GenerateTrackSubtitlesRequest,
        options: RequestOptions
    ): Pair<GenerateTrackSubtitlesResponse, Response>

    /** GET /video/v1/assets/{ASSET_ID}/shots */
    suspend fun getAssetShots(
        ASSETID: String,
        options: RequestOptions
    ): GetAssetShotsResponse

    /** GET /video/v1/assets/{ASSET_ID}/shots */
    suspend fun getAssetShotsWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Pair<GetAssetShotsResponse, Response>

    /** POST /video/v1/assets/{ASSET_ID}/shots */
    suspend fun generateAssetShots(
        ASSETID: String,
        body: GenerateAssetShotsRequest,
        options: RequestOptions
    ): GenerateAssetShotsResponse

    /** POST /video/v1/assets/{ASSET_ID}/shots */
    suspend fun generateAssetShotsWithResponse(
        ASSETID: String,
        body: GenerateAssetShotsRequest,
        options: RequestOptions
    ): Pair<GenerateAssetShotsResponse, Response>

    /** DELETE /video/v1/assets/{ASSET_ID}/shots */
    suspend fun deleteAssetShots(
        ASSETID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/assets/{ASSET_ID}/shots */
    suspend fun deleteAssetShotsWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Response
}
