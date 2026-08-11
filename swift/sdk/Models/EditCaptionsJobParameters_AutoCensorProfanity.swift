import Foundation

public struct EditCaptionsJobParameters_AutoCensorProfanity: Codable {
    public let detectionMethod: EditCaptionsJobParameters_AutoCensorProfanity_DetectionMethod?
    public let mode: EditCaptionsJobParameters_AutoCensorProfanity_Mode?
    public let alwaysCensor: [String]?
    public let neverCensor: [String]?

    public init(
        detectionMethod: EditCaptionsJobParameters_AutoCensorProfanity_DetectionMethod? = nil,
        mode: EditCaptionsJobParameters_AutoCensorProfanity_Mode? = nil,
        alwaysCensor: [String]? = nil,
        neverCensor: [String]? = nil
    ) {
        self.detectionMethod = detectionMethod
        self.mode = mode
        self.alwaysCensor = alwaysCensor
        self.neverCensor = neverCensor
    }

    enum CodingKeys: String, CodingKey {
        case detectionMethod = "detection_method"
        case mode
        case alwaysCensor = "always_censor"
        case neverCensor = "never_censor"
    }
}
