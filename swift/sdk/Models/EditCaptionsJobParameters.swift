import Foundation

public struct EditCaptionsJobParameters: Codable {
    public let assetId: String
    public let trackId: String
    public let autoCensorProfanity: EditCaptionsJobParameters_AutoCensorProfanity?
    public let replacements: [EditCaptionsJobParameters_Replacements]?
    public let uploadToMux: Bool?
    public let deleteOriginalTrack: Bool?
    public let trackNameSuffix: String?

    public init(
        assetId: String,
        trackId: String,
        autoCensorProfanity: EditCaptionsJobParameters_AutoCensorProfanity? = nil,
        replacements: [EditCaptionsJobParameters_Replacements]? = nil,
        uploadToMux: Bool? = nil,
        deleteOriginalTrack: Bool? = nil,
        trackNameSuffix: String? = nil
    ) {
        self.assetId = assetId
        self.trackId = trackId
        self.autoCensorProfanity = autoCensorProfanity
        self.replacements = replacements
        self.uploadToMux = uploadToMux
        self.deleteOriginalTrack = deleteOriginalTrack
        self.trackNameSuffix = trackNameSuffix
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case trackId = "track_id"
        case autoCensorProfanity = "auto_censor_profanity"
        case replacements
        case uploadToMux = "upload_to_mux"
        case deleteOriginalTrack = "delete_original_track"
        case trackNameSuffix = "track_name_suffix"
    }
}
