import Foundation

public struct NodeStateWaitingForSourceWorkflow: Codable {
    public let referenceId: String
    public let status: NodeStateWaitingForSourceWorkflow_Status
    public let workflowName: NodeStateWaitingForSourceWorkflow_WorkflowName
    public let sourceWorkflows: [String]

    public init(
        referenceId: String,
        status: NodeStateWaitingForSourceWorkflow_Status,
        workflowName: NodeStateWaitingForSourceWorkflow_WorkflowName,
        sourceWorkflows: [String]
    ) {
        self.referenceId = referenceId
        self.status = status
        self.workflowName = workflowName
        self.sourceWorkflows = sourceWorkflows
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case status
        case workflowName = "workflow_name"
        case sourceWorkflows = "source_workflows"
    }
}
