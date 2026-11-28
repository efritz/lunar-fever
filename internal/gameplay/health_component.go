package gameplay

type HealthComponent struct {
	Health    float32
	MaxHealth float32

	// dead is set once the entity's death has been announced, so that hits after it has died
	// do not announce it again.
	dead bool
}

type HealthComponentType struct{}

var healthComponentType = HealthComponentType{}

func (c *HealthComponent) ComponentType() HealthComponentType {
	return healthComponentType
}
