import Foundation

public struct FindScenesBinding: Codable {
    public let referenceId: String
    public let workflow: FindScenesBinding_Workflow
    public let inputs: [String]?
    public let params: FindScenesBindingParameters?

    public init(
        referenceId: String,
        workflow: FindScenesBinding_Workflow,
        inputs: [String]? = nil,
        params: FindScenesBindingParameters? = nil
    ) {
        self.referenceId = referenceId
        self.workflow = workflow
        self.inputs = inputs
        self.params = params
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case workflow
        case inputs
        case params
    }
}
