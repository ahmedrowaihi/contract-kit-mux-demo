import Foundation

public extension StreamingAPI {
    /// GET /{PLAYBACK_ID}.m3u8
    func getHlsManifest(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        redundantStreams: Bool? = nil,
        rokuTrickPlay: Bool? = nil,
        defaultSubtitlesLang: String? = nil,
        maxResolution: GetHlsManifest_Param_MaxResolution? = nil,
        minResolution: GetHlsManifest_Param_MinResolution? = nil,
        renditionOrder: GetHlsManifest_Param_RenditionOrder? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        excludePdt: Bool? = nil
    ) async throws -> String {
        return try await self.getHlsManifest(PLAYBACKID: PLAYBACKID, TOKEN: TOKEN, redundantStreams: redundantStreams, rokuTrickPlay: rokuTrickPlay, defaultSubtitlesLang: defaultSubtitlesLang, maxResolution: maxResolution, minResolution: minResolution, renditionOrder: renditionOrder, programStartTime: programStartTime, programEndTime: programEndTime, assetStartTime: assetStartTime, assetEndTime: assetEndTime, excludePdt: excludePdt, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}.m3u8
    func getHlsManifestWithResponse(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        redundantStreams: Bool? = nil,
        rokuTrickPlay: Bool? = nil,
        defaultSubtitlesLang: String? = nil,
        maxResolution: GetHlsManifest_Param_MaxResolution? = nil,
        minResolution: GetHlsManifest_Param_MinResolution? = nil,
        renditionOrder: GetHlsManifest_Param_RenditionOrder? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        excludePdt: Bool? = nil
    ) async throws -> (String, HTTPURLResponse) {
        return try await self.getHlsManifestWithResponse(PLAYBACKID: PLAYBACKID, TOKEN: TOKEN, redundantStreams: redundantStreams, rokuTrickPlay: rokuTrickPlay, defaultSubtitlesLang: defaultSubtitlesLang, maxResolution: maxResolution, minResolution: minResolution, renditionOrder: renditionOrder, programStartTime: programStartTime, programEndTime: programEndTime, assetStartTime: assetStartTime, assetEndTime: assetEndTime, excludePdt: excludePdt, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/{FILENAME}
    func getStaticRendition(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String? = nil
    ) async throws -> Data {
        return try await self.getStaticRendition(PLAYBACKID: PLAYBACKID, FILENAME: FILENAME, TOKEN: TOKEN, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/{FILENAME}
    func getStaticRenditionWithResponse(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String? = nil
    ) async throws -> (Data, HTTPURLResponse) {
        return try await self.getStaticRenditionWithResponse(PLAYBACKID: PLAYBACKID, FILENAME: FILENAME, TOKEN: TOKEN, options: RequestOptions())
    }
}
