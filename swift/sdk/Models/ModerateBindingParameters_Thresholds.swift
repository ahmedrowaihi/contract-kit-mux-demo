import Foundation

public struct ModerateBindingParameters_Thresholds: Codable {
    public let sexual: Double?
    public let violence: Double?

    public init(
        sexual: Double? = nil,
        violence: Double? = nil
    ) {
        self.sexual = sexual
        self.violence = violence
    }
}
