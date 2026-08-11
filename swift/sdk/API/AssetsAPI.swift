import Foundation

public protocol AssetsAPI {
    /// GET /video/v1/assets
    func listAssets(
        limit: Int32?,
        page: Int32?,
        cursor: String?,
        liveStreamId: String?,
        uploadId: String?,
        options: RequestOptions
    ) async throws -> ListAssetsResponse

    /// GET /video/v1/assets
    func listAssetsWithResponse(
        limit: Int32?,
        page: Int32?,
        cursor: String?,
        liveStreamId: String?,
        uploadId: String?,
        options: RequestOptions
    ) async throws -> (ListAssetsResponse, HTTPURLResponse)

    /// POST /video/v1/assets
    func createAsset(
        body: CreateAssetRequest,
        options: RequestOptions
    ) async throws -> AssetResponse

    /// POST /video/v1/assets
    func createAssetWithResponse(
        body: CreateAssetRequest,
        options: RequestOptions
    ) async throws -> (AssetResponse, HTTPURLResponse)

    /// GET /video/v1/assets/{ASSET_ID}
    func getAsset(
        ASSETID: String,
        options: RequestOptions
    ) async throws -> AssetResponse

    /// GET /video/v1/assets/{ASSET_ID}
    func getAssetWithResponse(
        ASSETID: String,
        options: RequestOptions
    ) async throws -> (AssetResponse, HTTPURLResponse)

    /// DELETE /video/v1/assets/{ASSET_ID}
    func deleteAsset(
        ASSETID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/assets/{ASSET_ID}
    func deleteAssetWithResponse(
        ASSETID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// PATCH /video/v1/assets/{ASSET_ID}
    func updateAsset(
        ASSETID: String,
        body: UpdateAssetRequest,
        options: RequestOptions
    ) async throws -> AssetResponse

    /// PATCH /video/v1/assets/{ASSET_ID}
    func updateAssetWithResponse(
        ASSETID: String,
        body: UpdateAssetRequest,
        options: RequestOptions
    ) async throws -> (AssetResponse, HTTPURLResponse)

    /// GET /video/v1/assets/{ASSET_ID}/input-info
    func getAssetInputInfo(
        ASSETID: String,
        options: RequestOptions
    ) async throws -> GetAssetInputInfoResponse

    /// GET /video/v1/assets/{ASSET_ID}/input-info
    func getAssetInputInfoWithResponse(
        ASSETID: String,
        options: RequestOptions
    ) async throws -> (GetAssetInputInfoResponse, HTTPURLResponse)

    /// POST /video/v1/assets/{ASSET_ID}/playback-ids
    func createAssetPlaybackId(
        ASSETID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ) async throws -> CreatePlaybackIDResponse

    /// POST /video/v1/assets/{ASSET_ID}/playback-ids
    func createAssetPlaybackIdWithResponse(
        ASSETID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ) async throws -> (CreatePlaybackIDResponse, HTTPURLResponse)

    /// GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
    func getAssetPlaybackId(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws -> GetAssetPlaybackIDResponse

    /// GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
    func getAssetPlaybackIdWithResponse(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws -> (GetAssetPlaybackIDResponse, HTTPURLResponse)

    /// DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
    func deleteAssetPlaybackId(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
    func deleteAssetPlaybackIdWithResponse(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// PUT /video/v1/assets/{ASSET_ID}/mp4-support
    func updateAssetMp4Support(
        ASSETID: String,
        body: UpdateAssetMP4SupportRequest,
        options: RequestOptions
    ) async throws -> AssetResponse

    /// PUT /video/v1/assets/{ASSET_ID}/mp4-support
    func updateAssetMp4SupportWithResponse(
        ASSETID: String,
        body: UpdateAssetMP4SupportRequest,
        options: RequestOptions
    ) async throws -> (AssetResponse, HTTPURLResponse)

    /// PUT /video/v1/assets/{ASSET_ID}/master-access
    func updateAssetMasterAccess(
        ASSETID: String,
        body: UpdateAssetMasterAccessRequest,
        options: RequestOptions
    ) async throws -> AssetResponse

    /// PUT /video/v1/assets/{ASSET_ID}/master-access
    func updateAssetMasterAccessWithResponse(
        ASSETID: String,
        body: UpdateAssetMasterAccessRequest,
        options: RequestOptions
    ) async throws -> (AssetResponse, HTTPURLResponse)

    /// POST /video/v1/assets/{ASSET_ID}/static-renditions
    func createAssetStaticRendition(
        ASSETID: String,
        body: CreateStaticRenditionRequest,
        options: RequestOptions
    ) async throws -> CreateStaticRenditionResponse

    /// POST /video/v1/assets/{ASSET_ID}/static-renditions
    func createAssetStaticRenditionWithResponse(
        ASSETID: String,
        body: CreateStaticRenditionRequest,
        options: RequestOptions
    ) async throws -> (CreateStaticRenditionResponse, HTTPURLResponse)

    /// DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID}
    func deleteAssetStaticRendition(
        ASSETID: String,
        STATICRENDITIONID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID}
    func deleteAssetStaticRenditionWithResponse(
        ASSETID: String,
        STATICRENDITIONID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// POST /video/v1/assets/{ASSET_ID}/tracks
    func createAssetTrack(
        ASSETID: String,
        body: CreateTrackRequest,
        options: RequestOptions
    ) async throws -> CreateTrackResponse

    /// POST /video/v1/assets/{ASSET_ID}/tracks
    func createAssetTrackWithResponse(
        ASSETID: String,
        body: CreateTrackRequest,
        options: RequestOptions
    ) async throws -> (CreateTrackResponse, HTTPURLResponse)

    /// DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
    func deleteAssetTrack(
        ASSETID: String,
        TRACKID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
    func deleteAssetTrackWithResponse(
        ASSETID: String,
        TRACKID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
    func updateAssetTrack(
        ASSETID: String,
        TRACKID: String,
        body: UpdateAssetTrackRequest,
        options: RequestOptions
    ) async throws -> UpdateAssetTrackResponse

    /// PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
    func updateAssetTrackWithResponse(
        ASSETID: String,
        TRACKID: String,
        body: UpdateAssetTrackRequest,
        options: RequestOptions
    ) async throws -> (UpdateAssetTrackResponse, HTTPURLResponse)

    /// POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles
    func generateAssetTrackSubtitles(
        ASSETID: String,
        TRACKID: String,
        body: GenerateTrackSubtitlesRequest,
        options: RequestOptions
    ) async throws -> GenerateTrackSubtitlesResponse

    /// POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles
    func generateAssetTrackSubtitlesWithResponse(
        ASSETID: String,
        TRACKID: String,
        body: GenerateTrackSubtitlesRequest,
        options: RequestOptions
    ) async throws -> (GenerateTrackSubtitlesResponse, HTTPURLResponse)

    /// GET /video/v1/assets/{ASSET_ID}/shots
    func getAssetShots(
        ASSETID: String,
        options: RequestOptions
    ) async throws -> GetAssetShotsResponse

    /// GET /video/v1/assets/{ASSET_ID}/shots
    func getAssetShotsWithResponse(
        ASSETID: String,
        options: RequestOptions
    ) async throws -> (GetAssetShotsResponse, HTTPURLResponse)

    /// POST /video/v1/assets/{ASSET_ID}/shots
    func generateAssetShots(
        ASSETID: String,
        body: GenerateAssetShotsRequest,
        options: RequestOptions
    ) async throws -> GenerateAssetShotsResponse

    /// POST /video/v1/assets/{ASSET_ID}/shots
    func generateAssetShotsWithResponse(
        ASSETID: String,
        body: GenerateAssetShotsRequest,
        options: RequestOptions
    ) async throws -> (GenerateAssetShotsResponse, HTTPURLResponse)

    /// DELETE /video/v1/assets/{ASSET_ID}/shots
    func deleteAssetShots(
        ASSETID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/assets/{ASSET_ID}/shots
    func deleteAssetShotsWithResponse(
        ASSETID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse
}
