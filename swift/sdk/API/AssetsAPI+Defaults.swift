import Foundation

public extension AssetsAPI {
    /// GET /video/v1/assets
    func listAssets(
        limit: Int32? = nil,
        page: Int32? = nil,
        cursor: String? = nil,
        liveStreamId: String? = nil,
        uploadId: String? = nil
    ) async throws -> ListAssetsResponse {
        return try await self.listAssets(limit: limit, page: page, cursor: cursor, liveStreamId: liveStreamId, uploadId: uploadId, options: RequestOptions())
    }

    /// GET /video/v1/assets
    func listAssetsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        cursor: String? = nil,
        liveStreamId: String? = nil,
        uploadId: String? = nil
    ) async throws -> (ListAssetsResponse, HTTPURLResponse) {
        return try await self.listAssetsWithResponse(limit: limit, page: page, cursor: cursor, liveStreamId: liveStreamId, uploadId: uploadId, options: RequestOptions())
    }

    /// POST /video/v1/assets
    func createAsset(
        body: CreateAssetRequest
    ) async throws -> AssetResponse {
        return try await self.createAsset(body: body, options: RequestOptions())
    }

    /// POST /video/v1/assets
    func createAssetWithResponse(
        body: CreateAssetRequest
    ) async throws -> (AssetResponse, HTTPURLResponse) {
        return try await self.createAssetWithResponse(body: body, options: RequestOptions())
    }

    /// GET /video/v1/assets/{ASSET_ID}
    func getAsset(
        ASSETID: String
    ) async throws -> AssetResponse {
        return try await self.getAsset(ASSETID: ASSETID, options: RequestOptions())
    }

    /// GET /video/v1/assets/{ASSET_ID}
    func getAssetWithResponse(
        ASSETID: String
    ) async throws -> (AssetResponse, HTTPURLResponse) {
        return try await self.getAssetWithResponse(ASSETID: ASSETID, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}
    func deleteAsset(
        ASSETID: String
    ) async throws {
        try await self.deleteAsset(ASSETID: ASSETID, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}
    func deleteAssetWithResponse(
        ASSETID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteAssetWithResponse(ASSETID: ASSETID, options: RequestOptions())
    }

    /// PATCH /video/v1/assets/{ASSET_ID}
    func updateAsset(
        ASSETID: String,
        body: UpdateAssetRequest
    ) async throws -> AssetResponse {
        return try await self.updateAsset(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// PATCH /video/v1/assets/{ASSET_ID}
    func updateAssetWithResponse(
        ASSETID: String,
        body: UpdateAssetRequest
    ) async throws -> (AssetResponse, HTTPURLResponse) {
        return try await self.updateAssetWithResponse(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// GET /video/v1/assets/{ASSET_ID}/input-info
    func getAssetInputInfo(
        ASSETID: String
    ) async throws -> GetAssetInputInfoResponse {
        return try await self.getAssetInputInfo(ASSETID: ASSETID, options: RequestOptions())
    }

    /// GET /video/v1/assets/{ASSET_ID}/input-info
    func getAssetInputInfoWithResponse(
        ASSETID: String
    ) async throws -> (GetAssetInputInfoResponse, HTTPURLResponse) {
        return try await self.getAssetInputInfoWithResponse(ASSETID: ASSETID, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/playback-ids
    func createAssetPlaybackId(
        ASSETID: String,
        body: CreatePlaybackIDRequest
    ) async throws -> CreatePlaybackIDResponse {
        return try await self.createAssetPlaybackId(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/playback-ids
    func createAssetPlaybackIdWithResponse(
        ASSETID: String,
        body: CreatePlaybackIDRequest
    ) async throws -> (CreatePlaybackIDResponse, HTTPURLResponse) {
        return try await self.createAssetPlaybackIdWithResponse(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
    func getAssetPlaybackId(
        ASSETID: String,
        PLAYBACKID: String
    ) async throws -> GetAssetPlaybackIDResponse {
        return try await self.getAssetPlaybackId(ASSETID: ASSETID, PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
    func getAssetPlaybackIdWithResponse(
        ASSETID: String,
        PLAYBACKID: String
    ) async throws -> (GetAssetPlaybackIDResponse, HTTPURLResponse) {
        return try await self.getAssetPlaybackIdWithResponse(ASSETID: ASSETID, PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
    func deleteAssetPlaybackId(
        ASSETID: String,
        PLAYBACKID: String
    ) async throws {
        try await self.deleteAssetPlaybackId(ASSETID: ASSETID, PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID}
    func deleteAssetPlaybackIdWithResponse(
        ASSETID: String,
        PLAYBACKID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteAssetPlaybackIdWithResponse(ASSETID: ASSETID, PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// PUT /video/v1/assets/{ASSET_ID}/mp4-support
    func updateAssetMp4Support(
        ASSETID: String,
        body: UpdateAssetMP4SupportRequest
    ) async throws -> AssetResponse {
        return try await self.updateAssetMp4Support(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/assets/{ASSET_ID}/mp4-support
    func updateAssetMp4SupportWithResponse(
        ASSETID: String,
        body: UpdateAssetMP4SupportRequest
    ) async throws -> (AssetResponse, HTTPURLResponse) {
        return try await self.updateAssetMp4SupportWithResponse(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/assets/{ASSET_ID}/master-access
    func updateAssetMasterAccess(
        ASSETID: String,
        body: UpdateAssetMasterAccessRequest
    ) async throws -> AssetResponse {
        return try await self.updateAssetMasterAccess(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/assets/{ASSET_ID}/master-access
    func updateAssetMasterAccessWithResponse(
        ASSETID: String,
        body: UpdateAssetMasterAccessRequest
    ) async throws -> (AssetResponse, HTTPURLResponse) {
        return try await self.updateAssetMasterAccessWithResponse(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/static-renditions
    func createAssetStaticRendition(
        ASSETID: String,
        body: CreateStaticRenditionRequest
    ) async throws -> CreateStaticRenditionResponse {
        return try await self.createAssetStaticRendition(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/static-renditions
    func createAssetStaticRenditionWithResponse(
        ASSETID: String,
        body: CreateStaticRenditionRequest
    ) async throws -> (CreateStaticRenditionResponse, HTTPURLResponse) {
        return try await self.createAssetStaticRenditionWithResponse(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID}
    func deleteAssetStaticRendition(
        ASSETID: String,
        STATICRENDITIONID: String
    ) async throws {
        try await self.deleteAssetStaticRendition(ASSETID: ASSETID, STATICRENDITIONID: STATICRENDITIONID, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID}
    func deleteAssetStaticRenditionWithResponse(
        ASSETID: String,
        STATICRENDITIONID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteAssetStaticRenditionWithResponse(ASSETID: ASSETID, STATICRENDITIONID: STATICRENDITIONID, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/tracks
    func createAssetTrack(
        ASSETID: String,
        body: CreateTrackRequest
    ) async throws -> CreateTrackResponse {
        return try await self.createAssetTrack(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/tracks
    func createAssetTrackWithResponse(
        ASSETID: String,
        body: CreateTrackRequest
    ) async throws -> (CreateTrackResponse, HTTPURLResponse) {
        return try await self.createAssetTrackWithResponse(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
    func deleteAssetTrack(
        ASSETID: String,
        TRACKID: String
    ) async throws {
        try await self.deleteAssetTrack(ASSETID: ASSETID, TRACKID: TRACKID, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
    func deleteAssetTrackWithResponse(
        ASSETID: String,
        TRACKID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteAssetTrackWithResponse(ASSETID: ASSETID, TRACKID: TRACKID, options: RequestOptions())
    }

    /// PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
    func updateAssetTrack(
        ASSETID: String,
        TRACKID: String,
        body: UpdateAssetTrackRequest
    ) async throws -> UpdateAssetTrackResponse {
        return try await self.updateAssetTrack(ASSETID: ASSETID, TRACKID: TRACKID, body: body, options: RequestOptions())
    }

    /// PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}
    func updateAssetTrackWithResponse(
        ASSETID: String,
        TRACKID: String,
        body: UpdateAssetTrackRequest
    ) async throws -> (UpdateAssetTrackResponse, HTTPURLResponse) {
        return try await self.updateAssetTrackWithResponse(ASSETID: ASSETID, TRACKID: TRACKID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles
    func generateAssetTrackSubtitles(
        ASSETID: String,
        TRACKID: String,
        body: GenerateTrackSubtitlesRequest
    ) async throws -> GenerateTrackSubtitlesResponse {
        return try await self.generateAssetTrackSubtitles(ASSETID: ASSETID, TRACKID: TRACKID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles
    func generateAssetTrackSubtitlesWithResponse(
        ASSETID: String,
        TRACKID: String,
        body: GenerateTrackSubtitlesRequest
    ) async throws -> (GenerateTrackSubtitlesResponse, HTTPURLResponse) {
        return try await self.generateAssetTrackSubtitlesWithResponse(ASSETID: ASSETID, TRACKID: TRACKID, body: body, options: RequestOptions())
    }

    /// GET /video/v1/assets/{ASSET_ID}/shots
    func getAssetShots(
        ASSETID: String
    ) async throws -> GetAssetShotsResponse {
        return try await self.getAssetShots(ASSETID: ASSETID, options: RequestOptions())
    }

    /// GET /video/v1/assets/{ASSET_ID}/shots
    func getAssetShotsWithResponse(
        ASSETID: String
    ) async throws -> (GetAssetShotsResponse, HTTPURLResponse) {
        return try await self.getAssetShotsWithResponse(ASSETID: ASSETID, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/shots
    func generateAssetShots(
        ASSETID: String,
        body: GenerateAssetShotsRequest
    ) async throws -> GenerateAssetShotsResponse {
        return try await self.generateAssetShots(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/assets/{ASSET_ID}/shots
    func generateAssetShotsWithResponse(
        ASSETID: String,
        body: GenerateAssetShotsRequest
    ) async throws -> (GenerateAssetShotsResponse, HTTPURLResponse) {
        return try await self.generateAssetShotsWithResponse(ASSETID: ASSETID, body: body, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}/shots
    func deleteAssetShots(
        ASSETID: String
    ) async throws {
        try await self.deleteAssetShots(ASSETID: ASSETID, options: RequestOptions())
    }

    /// DELETE /video/v1/assets/{ASSET_ID}/shots
    func deleteAssetShotsWithResponse(
        ASSETID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteAssetShotsWithResponse(ASSETID: ASSETID, options: RequestOptions())
    }
}
