import json

class Subject:
    def __init__(self, type: str, id: str, relation: str = None):
        self.type = type
        self.id = id
        self.relation = relation

    def to_dict(self):
        d = {"type": self.type, "id": self.id}
        if self.relation:
            d["relation"] = self.relation
        return d

class Resource:
    def __init__(self, type: str, id: str = None):
        self.type = type
        self.id = id

    def to_dict(self):
        d = {"type": self.type}
        if self.id:
            d["id"] = self.id
        return d

class Action:
    def __init__(self, name: str):
        self.name = name

    def to_dict(self):
        return {"name": self.name}

class Condition:
    def __init__(self, rule: str, context: dict = None):
        self.rule = rule
        self.context = context if context is not None else {}

    def to_dict(self):
        return {"rule": self.rule, "context": self.context}

class PolicyBuilder:
    def __init__(self):
        self._subjects = []
        self._resources = []
        self._actions = []
        self._conditions = []

    def with_subject(self, type: str, id: str, relation: str = None):
        self._subjects.append(Subject(type, id, relation))
        return self

    def with_resource(self, type: str, id: str = None):
        self._resources.append(Resource(type, id))
        return self

    def with_action(self, name: str):
        self._actions.append(Action(name))
        return self

    def with_condition(self, rule: str, context: dict = None):
        self._conditions.append(Condition(rule, context))
        return self

    def build(self) -> dict:
        policy = {}
        if self._subjects:
            policy["subjects"] = [s.to_dict() for s in self._subjects]
        if self._resources:
            policy["resources"] = [r.to_dict() for r in self._resources]
        if self._actions:
            policy["actions"] = [a.to_dict() for a in self._actions]
        if self._conditions:
            policy["conditions"] = [c.to_dict() for c in self._conditions]
        return policy

    def build_json(self) -> str:
        return json.dumps(self.build(), indent=2)

def send_policy_to_permify(policy_json: str, api_url: str = "http://localhost:8080/v1/policies", api_key: str = None):
    """
    Placeholder function to simulate sending a policy to the Permify API.
    In a real scenario, this would involve an HTTP POST request.
    """
    output = f"Sending policy to Permify API at {api_url}:\n{policy_json}"
    print(output)
    return output
    # import requests
    # headers = {"Content-Type": "application/json"}
    # if api_key:
    #     headers["Authorization"] = f"Bearer {api_key}"
    # try:
    #     response = requests.post(api_url, data=policy_json, headers=headers)
    #     response.raise_for_status()
    #     print("Policy successfully sent to Permify API.")
    #     return response.json()
    # except requests.exceptions.RequestException as e:
    #     print(f"Error sending policy to Permify API: {e}")
    #     return {"error": str(e)}

