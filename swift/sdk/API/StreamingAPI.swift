import Foundation

public protocol StreamingAPI {
    /// GET /{PLAYBACK_ID}.m3u8
    func getHlsManifest(
        PLAYBACKID: String,
        TOKEN: String?,
        redundantStreams: Bool?,
        rokuTrickPlay: Bool?,
        defaultSubtitlesLang: String?,
        maxResolution: GetHlsManifest_Param_MaxResolution?,
        minResolution: GetHlsManifest_Param_MinResolution?,
        renditionOrder: GetHlsManifest_Param_RenditionOrder?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        excludePdt: Bool?,
        options: RequestOptions
    ) async throws -> String

    /// GET /{PLAYBACK_ID}.m3u8
    func getHlsManifestWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        redundantStreams: Bool?,
        rokuTrickPlay: Bool?,
        defaultSubtitlesLang: String?,
        maxResolution: GetHlsManifest_Param_MaxResolution?,
        minResolution: GetHlsManifest_Param_MinResolution?,
        renditionOrder: GetHlsManifest_Param_RenditionOrder?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        excludePdt: Bool?,
        options: RequestOptions
    ) async throws -> (String, HTTPURLResponse)

    /// GET /{PLAYBACK_ID}/{FILENAME}
    func getStaticRendition(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String?,
        options: RequestOptions
    ) async throws -> Data

    /// GET /{PLAYBACK_ID}/{FILENAME}
    func getStaticRenditionWithResponse(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String?,
        options: RequestOptions
    ) async throws -> (Data, HTTPURLResponse)
}
