import Foundation

public extension EditCaptionsAPI {
    /// POST /robots/v0/jobs/edit-captions
    func createEditCaptionsJob(
        body: CreateEditCaptionsJobRequest
    ) async throws -> EditCaptionsJobResponse {
        return try await self.createEditCaptionsJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/edit-captions
    func createEditCaptionsJobWithResponse(
        body: CreateEditCaptionsJobRequest
    ) async throws -> (EditCaptionsJobResponse, HTTPURLResponse) {
        return try await self.createEditCaptionsJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/edit-captions/{JOB_ID}
    func getEditCaptionsJob(
        JOBID: String
    ) async throws -> EditCaptionsJobResponse {
        return try await self.getEditCaptionsJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/edit-captions/{JOB_ID}
    func getEditCaptionsJobWithResponse(
        JOBID: String
    ) async throws -> (EditCaptionsJobResponse, HTTPURLResponse) {
        return try await self.getEditCaptionsJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
