import Foundation

public struct EditCaptionsBindingParameters: Codable {
    public let autoCensorProfanity: EditCaptionsBindingParameters_AutoCensorProfanity?
    public let replacements: [EditCaptionsBindingParameters_Replacements]?
    public let uploadToMux: Bool?
    public let deleteOriginalTrack: Bool?
    public let trackNameSuffix: String?

    public init(
        autoCensorProfanity: EditCaptionsBindingParameters_AutoCensorProfanity? = nil,
        replacements: [EditCaptionsBindingParameters_Replacements]? = nil,
        uploadToMux: Bool? = nil,
        deleteOriginalTrack: Bool? = nil,
        trackNameSuffix: String? = nil
    ) {
        self.autoCensorProfanity = autoCensorProfanity
        self.replacements = replacements
        self.uploadToMux = uploadToMux
        self.deleteOriginalTrack = deleteOriginalTrack
        self.trackNameSuffix = trackNameSuffix
    }

    enum CodingKeys: String, CodingKey {
        case autoCensorProfanity = "auto_censor_profanity"
        case replacements
        case uploadToMux = "upload_to_mux"
        case deleteOriginalTrack = "delete_original_track"
        case trackNameSuffix = "track_name_suffix"
    }
}
